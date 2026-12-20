package observatory

import (
	"errors"
	"slices"
	"time"

	"github.com/apernet/quic-go"
	"github.com/apernet/quic-go/http3"
	"github.com/xtls/xray-core/app/observatory/extension"
	"google.golang.org/protobuf/proto"
)

const (
	deadDelayMs                  int64 = 99999999
	defaultSyntheticAliveDelayMs int64 = 500
)

const (
	runtimeFeedbackDownThreshold    = 2
	runtimeFeedbackRecoverThreshold = 7
)

type runtimeFeedbackState struct {
	Alive          bool
	EverAlive      bool
	Delay          int64
	Reason         string
	LastTryTime    int64
	LastSeenTime   int64
	SuccessStreak  int
	FailureStreak  int
	lastTryUnixNs  int64
	lastSeenUnixNs int64
}

type runtimeFeedbackOverlay struct {
	statusByTag map[string]*runtimeFeedbackState
}

// RuntimeFeedbackOverlayBridge 供 burst observatory 复用运行时业务覆盖层。
type RuntimeFeedbackOverlayBridge struct {
	overlay *runtimeFeedbackOverlay
}

func newRuntimeFeedbackOverlay() *runtimeFeedbackOverlay {
	return &runtimeFeedbackOverlay{statusByTag: make(map[string]*runtimeFeedbackState)}
}

func NewRuntimeFeedbackOverlayBridge() *RuntimeFeedbackOverlayBridge {
	return &RuntimeFeedbackOverlayBridge{overlay: newRuntimeFeedbackOverlay()}
}

// isGracefulQUICClose 判断错误是否为本端或上游的 QUIC/h3 优雅关闭。
// 0 与 0x100（H3_NO_ERROR）只表示该连接按协议正常结束，不构成线路故障证据。
func isGracefulQUICClose(err error) bool {
	if err == nil {
		return false
	}
	var h3Error *http3.Error
	if errors.As(err, &h3Error) {
		return isGracefulQUICCode(uint64(h3Error.ErrorCode))
	}
	var applicationError *quic.ApplicationError
	if errors.As(err, &applicationError) {
		return isGracefulQUICCode(uint64(applicationError.ErrorCode))
	}
	var streamError *quic.StreamError
	if errors.As(err, &streamError) {
		return isGracefulQUICCode(uint64(streamError.ErrorCode))
	}
	return false
}

func isGracefulQUICCode(code uint64) bool {
	return code == 0 || code == uint64(http3.ErrCodeNoError)
}

// isGracefulCloseFailure 判断失败信号是否只是入站流的优雅关闭。
// vless 出站读取客户端 UDP 流时可能拿到 h3 的 0x100：那是入站收流结束，不是出站线路故障。
func isGracefulCloseFailure(signal *extension.OutboundSignal) bool {
	switch signal.Kind {
	case extension.OutboundSignalDialFailure, extension.OutboundSignalPreRelayProxyFailure:
		return isGracefulQUICClose(signal.Cause)
	default:
		return false
	}
}

func (b *RuntimeFeedbackOverlayBridge) Apply(signal *extension.OutboundSignal) {
	b.overlay.applyWithStatus(signal, nil, 0)
}

func (b *RuntimeFeedbackOverlayBridge) ApplyWithStatus(signal *extension.OutboundSignal, base *OutboundStatus) {
	b.overlay.applyWithStatus(signal, base, outboundStatusTimestamp(base, nil))
}

// ApplyWithStatusAt 允许调用方传入更精确的 base 时间戳，避免秒级时间戳掩盖新探测结果。
func (b *RuntimeFeedbackOverlayBridge) ApplyWithStatusAt(signal *extension.OutboundSignal, base *OutboundStatus, baseTimestamp int64) {
	b.overlay.applyWithStatus(signal, base, baseTimestamp)
}

func (b *RuntimeFeedbackOverlayBridge) Merge(base []*OutboundStatus) []*OutboundStatus {
	return b.overlay.merge(base, nil)
}

// MergeWithTimestamps 允许 burst observatory 用健康探测时间戳压过更旧的业务失败覆盖层。
func (b *RuntimeFeedbackOverlayBridge) MergeWithTimestamps(base []*OutboundStatus, timestamps map[string]int64) []*OutboundStatus {
	return b.overlay.merge(base, timestamps)
}

func (b *RuntimeFeedbackOverlayBridge) Prune(tags []string) {
	b.overlay.prune(tags)
}

func (o *runtimeFeedbackOverlay) prune(tags []string) {
	if len(o.statusByTag) == 0 {
		return
	}
	for tag := range o.statusByTag {
		if !slices.Contains(tags, tag) {
			delete(o.statusByTag, tag)
		}
	}
}

func (o *runtimeFeedbackOverlay) apply(signal *extension.OutboundSignal) {
	o.applyWithStatus(signal, nil, 0)
}

func (o *runtimeFeedbackOverlay) applyWithStatus(signal *extension.OutboundSignal, base *OutboundStatus, baseTimestamp int64) {
	if signal == nil || signal.OutboundTag == "" {
		return
	}
	if isGracefulCloseFailure(signal) {
		return
	}
	state, found := o.statusByTag[signal.OutboundTag]
	if signal.Kind == extension.OutboundSignalDialSuccess {
		// 底层 TCP 建连成功不代表代理握手或业务回包成功，不能清零失败 streak 或拉活死节点。
		if !found && base == nil {
			return
		}
		if found {
			state.refreshFromBase(base, baseTimestamp)
			if state.Alive {
				now := time.Now()
				state.LastTryTime = now.Unix()
				state.lastTryUnixNs = now.UnixNano()
			}
		}
		return
	}
	if !found {
		state = &runtimeFeedbackState{}
		o.statusByTag[signal.OutboundTag] = state
		state.seedFromBase(base)
	} else {
		state.refreshFromBase(base, baseTimestamp)
	}
	now := time.Now()
	state.LastTryTime = now.Unix()
	state.lastTryUnixNs = now.UnixNano()
	switch signal.Kind {
	case extension.OutboundSignalDialFailure, extension.OutboundSignalPreRelayProxyFailure:
		state.FailureStreak++
		state.SuccessStreak = 0
		if !state.EverAlive || state.FailureStreak >= runtimeFeedbackDownThreshold {
			state.Alive = false
			state.Delay = deadDelayMs
			state.Reason = signal.Reason
		}
	case extension.OutboundSignalRelaySuccess:
		state.SuccessStreak++
		state.FailureStreak = 0
		if !state.EverAlive || state.Alive || state.SuccessStreak >= runtimeFeedbackRecoverThreshold {
			state.Alive = true
			state.EverAlive = true
			if signal.DelayMs > 0 {
				state.Delay = signal.DelayMs
			} else {
				state.Delay = 0
			}
			state.Reason = ""
			state.LastSeenTime = now.Unix()
			state.lastSeenUnixNs = now.UnixNano()
		}
	}
}

func (s *runtimeFeedbackState) seedFromBase(base *OutboundStatus) {
	if base == nil {
		return
	}
	s.resetFromBase(base, outboundStatusTimestamp(base, nil))
}

// refreshFromBase 用更近的探测结果覆盖旧业务态，避免失败 streak 跨探测周期累积。
func (s *runtimeFeedbackState) refreshFromBase(base *OutboundStatus, baseTimestamp int64) {
	if base == nil || baseTimestamp <= 0 {
		return
	}
	if baseTimestamp < runtimeFeedbackTimestamp(s) {
		return
	}
	s.resetFromBase(base, baseTimestamp)
}

// resetFromBase 按最新探测结果重置 overlay 状态，并清空业务成功/失败 streak。
func (s *runtimeFeedbackState) resetFromBase(base *OutboundStatus, baseTimestamp int64) {
	if base == nil {
		return
	}
	if baseTimestamp <= 0 {
		baseTimestamp = outboundStatusTimestamp(base, nil)
	}
	baseTryTime := base.LastTryTime
	if baseTryTime == 0 && baseTimestamp > 0 {
		baseTryTime = baseTimestamp / int64(time.Second)
	}
	baseSeenTime := base.LastSeenTime
	if baseSeenTime == 0 && base.Alive && baseTimestamp > 0 {
		baseSeenTime = baseTimestamp / int64(time.Second)
	}
	s.Alive = base.Alive
	s.Delay = base.Delay
	s.Reason = base.LastErrorReason
	s.LastTryTime = baseTryTime
	s.LastSeenTime = baseSeenTime
	s.lastTryUnixNs = baseTimestamp
	s.lastSeenUnixNs = baseSeenTime * int64(time.Second)
	if base.Alive && baseTimestamp > s.lastSeenUnixNs {
		s.lastSeenUnixNs = baseTimestamp
	}
	s.SuccessStreak = 0
	s.FailureStreak = 0
	if base.Alive || base.LastSeenTime > 0 || (base.HealthPing != nil && base.HealthPing.All > base.HealthPing.Fail) {
		s.EverAlive = true
	}
}

func (o *runtimeFeedbackOverlay) merge(base []*OutboundStatus, timestamps map[string]int64) []*OutboundStatus {
	result := make([]*OutboundStatus, 0, len(base)+len(o.statusByTag))
	seen := make(map[string]struct{}, len(base))
	for _, status := range base {
		if status == nil {
			continue
		}
		merged := o.applyToStatus(status, timestamps)
		result = append(result, merged)
		seen[merged.OutboundTag] = struct{}{}
	}
	for tag := range o.statusByTag {
		if _, found := seen[tag]; found {
			continue
		}
		if synthetic := o.synthesize(tag); synthetic != nil {
			result = append(result, synthetic)
		}
	}
	return result
}

func (o *runtimeFeedbackOverlay) applyToStatus(base *OutboundStatus, timestamps map[string]int64) *OutboundStatus {
	if base == nil {
		return nil
	}
	state, found := o.statusByTag[base.OutboundTag]
	if !found {
		return cloneOutboundStatus(base)
	}
	baseTimestamp := outboundStatusTimestamp(base, timestamps)
	if baseTimestamp >= runtimeFeedbackTimestamp(state) {
		state.resetFromBase(base, baseTimestamp)
		return cloneOutboundStatus(base)
	}
	if base.Alive && state.FailureStreak > 0 && state.FailureStreak < runtimeFeedbackDownThreshold {
		cloned := cloneOutboundStatus(base)
		cloned.LastTryTime = maxInt64(cloned.LastTryTime, state.LastTryTime)
		return cloned
	}
	cloned := cloneOutboundStatus(base)
	cloned.LastTryTime = maxInt64(cloned.LastTryTime, state.LastTryTime)
	if state.LastSeenTime > 0 {
		cloned.LastSeenTime = maxInt64(cloned.LastSeenTime, state.LastSeenTime)
	}
	cloned.Alive = state.Alive
	if state.Alive {
		if state.Delay > 0 && state.Delay < deadDelayMs {
			cloned.Delay = state.Delay
		} else if !base.Alive || cloned.Delay <= 0 || cloned.Delay >= deadDelayMs {
			cloned.Delay = defaultSyntheticAliveDelayMs
			if cloned.HealthPing != nil && (cloned.HealthPing.Average <= 0 || cloned.HealthPing.All <= cloned.HealthPing.Fail) {
				cloned.HealthPing = nil
			}
		}
	} else if cloned.Delay <= 0 || cloned.Delay < deadDelayMs {
		cloned.Delay = deadDelayMs
	}
	cloned.LastErrorReason = state.Reason
	return cloned
}

func (o *runtimeFeedbackOverlay) synthesize(tag string) *OutboundStatus {
	if tag == "" {
		return nil
	}
	state, found := o.statusByTag[tag]
	if !found {
		return nil
	}
	status := &OutboundStatus{
		OutboundTag:     tag,
		Alive:           state.Alive,
		Delay:           state.Delay,
		LastTryTime:     state.LastTryTime,
		LastSeenTime:    state.LastSeenTime,
		LastErrorReason: state.Reason,
	}
	if status.Alive && (status.Delay <= 0 || status.Delay >= deadDelayMs) {
		status.Delay = defaultSyntheticAliveDelayMs
	}
	if !status.Alive && status.Delay <= 0 {
		status.Delay = deadDelayMs
	}
	return status
}

func runtimeFeedbackTimestamp(state *runtimeFeedbackState) int64 {
	return maxInt64(state.lastTryUnixNs, state.lastSeenUnixNs)
}

func outboundStatusTimestamp(status *OutboundStatus, timestamps map[string]int64) int64 {
	if status == nil {
		return 0
	}
	secTs := maxInt64(status.LastTryTime, status.LastSeenTime) * int64(time.Second)
	if timestamps != nil {
		if ts, found := timestamps[status.OutboundTag]; found {
			return maxInt64(ts, secTs)
		}
	}
	return secTs
}

func cloneOutboundStatus(status *OutboundStatus) *OutboundStatus {
	if status == nil {
		return nil
	}
	return proto.Clone(status).(*OutboundStatus)
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
