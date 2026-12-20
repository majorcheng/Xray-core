package session

import (
	"context"
	"errors"

	"github.com/xtls/xray-core/app/observatory/extension"
)

type outboundSignalContextKey struct{}

var trackedOutboundSignalContextKey outboundSignalContextKey

// TrackedRequestSignalFeedback 接收业务路径上报的 outbound 成功/失败事件。
type TrackedRequestSignalFeedback interface {
	SubmitOutboundSignal(signal *extension.OutboundSignal)
}

// TrackedRequestRelayState 记录当前请求各 outbound hop 是否已经进入真实转发阶段。
type TrackedRequestRelayState interface {
	MarkRelayEstablished(tag string) bool
	RelayEstablished(tag string) bool
}

// TrackedOutboundSignal 把业务事件 tracker 绑定到当前请求上下文。
func TrackedOutboundSignal(ctx context.Context, tracker TrackedRequestSignalFeedback) context.Context {
	if tracker == nil {
		return ctx
	}
	return context.WithValue(ctx, trackedOutboundSignalContextKey, tracker)
}

// CurrentOutboundTag 返回当前请求上下文里最内层 outbound tag。
func CurrentOutboundTag(ctx context.Context) string {
	outbounds := OutboundsFromContext(ctx)
	if len(outbounds) == 0 {
		return ""
	}
	return outbounds[len(outbounds)-1].Tag
}

func outboundSignalTrackerFromContext(ctx context.Context) TrackedRequestSignalFeedback {
	tracker, _ := ctx.Value(trackedOutboundSignalContextKey).(TrackedRequestSignalFeedback)
	return tracker
}

func outboundRelayStateFromContext(ctx context.Context) TrackedRequestRelayState {
	tracker, _ := ctx.Value(trackedOutboundSignalContextKey).(TrackedRequestRelayState)
	return tracker
}

func submitOutboundErrorTracker(ctx context.Context, err error) {
	if err == nil {
		return
	}
	if errorTracker := ctx.Value(trackedConnectionErrorKey); errorTracker != nil {
		errorTracker := errorTracker.(TrackedRequestErrorFeedback)
		errorTracker.SubmitError(err)
	}
}

// SubmitOutboundSignalToOriginator 把业务事件回灌给请求发起方挂载的 tracker。
func SubmitOutboundSignalToOriginator(ctx context.Context, signal *extension.OutboundSignal) {
	tracker := outboundSignalTrackerFromContext(ctx)
	if tracker == nil || signal == nil {
		return
	}
	copySignal := *signal
	if copySignal.OutboundTag == "" {
		copySignal.OutboundTag = CurrentOutboundTag(ctx)
	}
	if copySignal.OutboundTag == "" {
		return
	}
	tracker.SubmitOutboundSignal(&copySignal)
}

type nonLinkFailureError struct {
	err error
}

func (e nonLinkFailureError) Error() string { return e.err.Error() }

func (e nonLinkFailureError) Unwrap() error { return e.err }

func (nonLinkFailureError) NonLinkOutboundFailure() bool { return true }

// MarkOutboundTargetOrCapabilityError 标记错误属于目标侧拒绝或出站协议能力不支持，
// 不计作客户端到代理节点的链路故障。
func MarkOutboundTargetOrCapabilityError(err error) error {
	if err == nil {
		return nil
	}
	return nonLinkFailureError{err: err}
}

// IsNonLinkOutboundFailure 判断错误是否属于不应触发出站下线的目标拒绝或协议不支持。
func IsNonLinkOutboundFailure(err error) bool {
	var target interface{ NonLinkOutboundFailure() bool }
	return errors.As(err, &target) && target.NonLinkOutboundFailure()
}

func submitOutboundFailureSignal(ctx context.Context, kind extension.OutboundSignalKind, err error) {
	if err == nil {
		return
	}
	submitOutboundErrorTracker(ctx, err)
	if IsNonLinkOutboundFailure(err) {
		return
	}
	SubmitOutboundSignalToOriginator(ctx, &extension.OutboundSignal{
		Kind:   kind,
		Reason: err.Error(),
		Cause:  err,
	})
}

// SubmitOutboundDialFailureToOriginator 上报真实拨号失败。
func SubmitOutboundDialFailureToOriginator(ctx context.Context, err error) {
	submitOutboundFailureSignal(ctx, extension.OutboundSignalDialFailure, err)
}

// SubmitOutboundPreRelayProxyFailureToOriginator 上报进入真实转发前的代理处理失败。
func SubmitOutboundPreRelayProxyFailureToOriginator(ctx context.Context, err error) {
	if OutboundRelayEstablished(ctx) {
		return
	}
	submitOutboundFailureSignal(ctx, extension.OutboundSignalPreRelayProxyFailure, err)
}

// SubmitOutboundDialSuccessToOriginator 上报底层真实拨号成功。
func SubmitOutboundDialSuccessToOriginator(ctx context.Context) {
	SubmitOutboundSignalToOriginator(ctx, &extension.OutboundSignal{Kind: extension.OutboundSignalDialSuccess})
}

// NoteOutboundRelayEstablished 在请求首次进入真实转发时上报成功。
func NoteOutboundRelayEstablished(ctx context.Context) {
	state := outboundRelayStateFromContext(ctx)
	tag := CurrentOutboundTag(ctx)
	if state == nil || tag == "" {
		return
	}
	if state.MarkRelayEstablished(tag) {
		SubmitOutboundSignalToOriginator(ctx, &extension.OutboundSignal{Kind: extension.OutboundSignalRelaySuccess})
	}
}

// OutboundRelayEstablished 返回当前 outbound hop 是否已经进入真实转发阶段。
func OutboundRelayEstablished(ctx context.Context) bool {
	state := outboundRelayStateFromContext(ctx)
	tag := CurrentOutboundTag(ctx)
	if state == nil || tag == "" {
		return false
	}
	return state.RelayEstablished(tag)
}
