package observatory

import (
	"math"
	"strings"
	"sync"
	"time"

	"github.com/xtls/xray-core/app/observatory/extension"
)

const (
	qualityRecentBuckets          = 12
	qualityHistoryBuckets         = 132
	qualityProbeSamples           = 20
	qualityConnectFailureWindow   = 25 * time.Second
	qualityTransportFailureWindow = 10 * time.Second
)

type qualityMoments struct {
	samples, failures       uint64
	sum, squares, variation float64
	latest                  time.Duration
	lastFailed              bool
	updated                 time.Time
}

func (m *qualityMoments) add(now time.Time, duration time.Duration, failed bool) {
	m.samples++
	if !now.Before(m.updated) {
		m.updated, m.latest, m.lastFailed = now, duration, failed
	}
	if failed {
		m.failures++
		return
	}
	x := float64(duration)
	m.sum += x
	m.squares += x * x
}

func (m *qualityMoments) merge(other qualityMoments) {
	m.samples += other.samples
	m.failures += other.failures
	m.sum += other.sum
	m.squares += other.squares
	m.variation += other.variation
	if other.updated.After(m.updated) {
		m.updated, m.latest, m.lastFailed = other.updated, other.latest, other.lastFailed
	}
}

func (m qualityMoments) snapshot(ttl time.Duration) extension.QualityLatency {
	result := extension.QualityLatency{Samples: m.samples, Failures: m.failures, Updated: m.updated, Latest: m.latest, LastFailed: m.lastFailed}
	if !m.updated.IsZero() {
		result.FreshUntil = m.updated.Add(ttl)
	}
	if n := m.samples - m.failures; n > 0 {
		mean := m.sum / float64(n)
		result.Mean = time.Duration(mean)
		result.Deviation = time.Duration(math.Max(m.variation/float64(n), math.Sqrt(math.Max(0, m.squares/float64(n)-mean*mean))))
	}
	return result
}

type qualityBucket struct {
	epoch                    int64
	used                     bool
	rtt, connect             qualityMoments
	sent, lost               uint64
	closed, failed           uint64
	corrected                bool
	lossUpdated              time.Time
	connectionFailureUpdated time.Time
}

type qualityHealth struct {
	failures      int
	firstFailure  time.Time
	failureEpoch  int64
	down          bool
	recovery      int
	recoveryEpoch int64
}

func (h *qualityHealth) record(now time.Time, epoch int64, failed bool, consecutiveWindow time.Duration) {
	if failed {
		if consecutiveWindow == 0 && h.failures > 0 && h.failureEpoch == epoch {
			return
		}
		if h.failures == 0 || consecutiveWindow > 0 && now.Sub(h.firstFailure) > consecutiveWindow {
			h.failures, h.firstFailure = 0, now
		}
		h.failures++
		h.failureEpoch = epoch
		h.recovery = 0
		if h.failures >= 2 {
			h.down = true
		}
		return
	}
	h.failures = 0
	if h.down && (h.recovery == 0 || epoch != h.recoveryEpoch) {
		h.recovery++
		h.recoveryEpoch = epoch
		if h.recovery >= 3 {
			h.down, h.recovery = false, 0
		}
	}
}

type qualityConnection struct {
	stats              func() extension.TransportQualitySample
	previous           extension.TransportQualitySample
	handshake          bool
	skipConnectLatency bool
	peer               string
}

type qualityProbeSample struct {
	at       time.Time
	duration time.Duration
	failed   bool
}

type outboundQualityState struct {
	generation                                  uint64
	reporter                                    bool
	hasTransportReporter                        bool
	version                                     uint64
	updated                                     time.Time
	reason                                      string
	probeHealth, connectHealth, transportHealth qualityHealth
	probes                                      [qualityProbeSamples]qualityProbeSample
	probeIndex                                  int
	probeTTL                                    time.Duration
	buckets                                     []qualityBucket
	connections                                 map[uint64]*qualityConnection
}

// QualityProbe 将探测开始时的出站代次传到完成点，旧探测不能污染替换后的出站。
type QualityProbe struct {
	tag             string
	generation      uint64
	FreshConnection bool
}

// QualityStore 由 standard/burst 共用；只在新 Champion 显式启用后采样。
type QualityStore struct {
	mu                                sync.Mutex
	selectors                         []string
	states                            map[string]*outboundQualityState
	sequence                          uint64
	started, enabled, running, closed bool
	done                              chan struct{}
	now                               func() time.Time
	cached                            extension.OutboundQualitySnapshot
	cacheDirty                        bool
	cacheUntil                        time.Time
}

func NewQualityStore(selectors []string) *QualityStore {
	return &QualityStore{selectors: append([]string(nil), selectors...), states: make(map[string]*outboundQualityState), done: make(chan struct{}), now: time.Now}
}

func (s *QualityStore) matches(tag string) bool {
	for _, prefix := range s.selectors {
		if strings.HasPrefix(tag, prefix) {
			return true
		}
	}
	return false
}

func (s *QualityStore) newStateLocked(tag string) *outboundQualityState {
	if old := s.states[tag]; old != nil {
		clear(old.connections)
	}
	s.sequence++
	v := &outboundQualityState{generation: s.sequence, connections: make(map[uint64]*qualityConnection)}
	s.states[tag] = v
	s.cacheDirty = true
	return v
}

func (s *QualityStore) runLocked() {
	if !s.started || !s.enabled || s.running || s.closed {
		return
	}
	s.running = true
	go func() {
		ticker := time.NewTicker(extension.QualityInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.sample()
			case <-s.done:
				return
			}
		}
	}()
}

func (s *QualityStore) Start() { s.mu.Lock(); defer s.mu.Unlock(); s.started = true; s.runLocked() }

// ponytail: 启用状态随 observatory 实例生存；若需热关闭采样，再增加消费者计数。
func (s *QualityStore) Enable() { s.mu.Lock(); defer s.mu.Unlock(); s.enabled = true; s.runLocked() }

func (s *QualityStore) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.done)
		clear(s.states)
		s.cached = extension.OutboundQualitySnapshot{}
		s.cacheDirty = true
		s.cacheUntil = time.Time{}
	}
}

type qualityReporter struct {
	store      *QualityStore
	tag        string
	generation uint64
}

func (s *QualityStore) Reporter(tag string) extension.OutboundQualityReporter {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || tag == "" || !s.matches(tag) {
		return nil
	}
	v := s.newStateLocked(tag)
	v.reporter = true
	return &qualityReporter{store: s, tag: tag, generation: v.generation}
}

func (r *qualityReporter) Enabled() bool {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	v := r.store.states[r.tag]
	return r.store.enabled && !r.store.closed && v != nil && v.generation == r.generation
}

func (r *qualityReporter) Close() {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if v := r.store.states[r.tag]; v != nil && v.generation == r.generation {
		clear(v.connections)
		delete(r.store.states, r.tag)
		r.store.cacheDirty = true
	}
}

func qualityEpoch(now time.Time) int64 { return now.UnixNano() / int64(extension.QualityInterval) }

func qualityEpochEnd(now time.Time) time.Time {
	return time.Unix(0, (qualityEpoch(now)+1)*int64(extension.QualityInterval))
}

func qualityCacheDeadline(now, current, candidate time.Time) time.Time {
	if candidate.IsZero() || !candidate.After(now) {
		return current
	}
	if candidate.Before(current) {
		return candidate
	}
	return current
}

func (v *outboundQualityState) bucket(now time.Time) *qualityBucket {
	if v.buckets == nil {
		v.buckets = make([]qualityBucket, qualityHistoryBuckets)
	}
	epoch := qualityEpoch(now)
	b := &v.buckets[uint64(epoch)%qualityHistoryBuckets]
	if !b.used || b.epoch != epoch {
		*b = qualityBucket{epoch: epoch, used: true}
	}
	return b
}

func (s *QualityStore) Prune(tags []string) {
	current := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		current[tag] = struct{}{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for tag, v := range s.states {
		// 有 reporter 的状态由 handler 注销，旧 selector 快照不能删除刚加入的出站。
		if _, ok := current[tag]; !ok && !v.reporter {
			clear(v.connections)
			delete(s.states, tag)
			s.cacheDirty = true
		}
	}
}

func (s *QualityStore) changed(v *outboundQualityState, now time.Time) {
	s.sequence++
	v.version, v.updated = s.sequence, now
}

func (r *qualityReporter) ReportTransport(event extension.TransportQualityEvent) {
	s := r.store
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.states[r.tag]
	if !s.enabled || s.closed || v == nil || v.generation != r.generation {
		return
	}
	now := s.now()
	v.hasTransportReporter = true
	if event.Kind == extension.TransportQualityStarted {
		v.connections[event.ID] = &qualityConnection{skipConnectLatency: event.SkipConnectLatency}
		return
	}
	c := v.connections[event.ID]
	if c == nil {
		return
	}
	switch event.Kind {
	case extension.TransportQualityAttached:
		c.stats, c.peer = event.Stats, event.Peer
	case extension.TransportQualityHandshake:
		if c.handshake {
			return
		}
		c.handshake = true
		if !c.skipConnectLatency {
			v.bucket(now).connect.add(now, event.Duration, false)
		}
		if v.connectHealth.down || v.connectHealth.failures > 0 {
			s.cacheDirty = true
		}
		v.connectHealth.record(now, qualityEpoch(now), false, qualityConnectFailureWindow)
		s.changed(v, now)
	case extension.TransportQualityClosed:
		if event.Sample != nil {
			s.addSampleLocked(v, c, *event.Sample, now)
		}
		delete(v.connections, event.ID)
		if c.handshake {
			b := v.bucket(now)
			b.closed++
			if event.Failed {
				b.failed++
				b.connectionFailureUpdated = now
				v.transportHealth.record(now, qualityEpoch(now), true, qualityTransportFailureWindow)
			}
		} else if event.Failed {
			if !c.skipConnectLatency {
				v.bucket(now).connect.add(now, 0, true)
			}
			v.connectHealth.record(now, qualityEpoch(now), true, qualityConnectFailureWindow)
		}
		if event.Failed {
			s.cacheDirty = true
			v.reason = event.Reason
		}
		if c.handshake || event.Failed {
			s.changed(v, now)
		}
	}
}

// RecordSignal 为未接入物理连接 ReportTransport 的出站（如 MASQUE、HTTP、普通 TCP）
// 提供按 5s 周期去重的业务故障快速感知；已接入物理连接上报的出站跳过，避免重复计数。
func (s *QualityStore) RecordSignal(signal *extension.OutboundSignal) {
	if signal == nil || signal.OutboundTag == "" || isGracefulCloseFailure(signal) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.enabled || s.closed || !s.matches(signal.OutboundTag) {
		return
	}
	v := s.states[signal.OutboundTag]
	if v == nil {
		v = s.newStateLocked(signal.OutboundTag)
	}
	if v.hasTransportReporter {
		return
	}
	now := s.now()
	epoch := qualityEpoch(now)
	switch signal.Kind {
	case extension.OutboundSignalDialFailure, extension.OutboundSignalPreRelayProxyFailure:
		v.transportHealth.record(now, epoch, true, 0)
		v.reason = signal.Reason
		s.cacheDirty = true
		s.changed(v, now)
	case extension.OutboundSignalRelaySuccess:
		if v.transportHealth.failures > 0 || v.transportHealth.down {
			v.transportHealth.record(now, epoch, false, 0)
			s.cacheDirty = true
			s.changed(v, now)
		}
	}
}

func (s *QualityStore) BeginProbe(tag string, ttl time.Duration) QualityProbe {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.enabled || s.closed || !s.matches(tag) {
		return QualityProbe{}
	}
	v := s.states[tag]
	if v == nil {
		v = s.newStateLocked(tag)
	}
	v.probeTTL = ttl
	return QualityProbe{tag: tag, generation: v.generation, FreshConnection: v.connectHealth.down}
}

func (s *QualityStore) RecordProbe(probe QualityProbe, elapsed time.Duration, failed bool, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.states[probe.tag]
	if s.closed || v == nil || v.generation != probe.generation {
		return
	}
	now := s.now()
	v.probes[v.probeIndex%qualityProbeSamples] = qualityProbeSample{at: now, duration: elapsed, failed: failed}
	v.probeIndex = (v.probeIndex + 1) % qualityProbeSamples
	v.probeHealth.record(now, qualityEpoch(now), failed, 0)
	if !failed {
		// 本地 healthcheck 往返可验证已建立的传输路径，不能验证新握手能力。
		v.transportHealth.record(now, qualityEpoch(now), false, qualityTransportFailureWindow)
	}
	s.cacheDirty = true
	if failed {
		v.reason = reason
	}
	s.changed(v, now)
}

func (s *QualityStore) sample() {
	type observation struct {
		state      *outboundQualityState
		connection *qualityConnection
		id         uint64
		read       func() extension.TransportQualitySample
	}
	s.mu.Lock()
	var pending []observation
	for _, v := range s.states {
		for id, c := range v.connections {
			if c.stats != nil {
				pending = append(pending, observation{v, c, id, c.stats})
			}
		}
	}
	s.mu.Unlock()
	for _, p := range pending {
		stats := p.read()
		s.mu.Lock()
		if !s.closed && p.state.connections[p.id] == p.connection {
			s.addSampleLocked(p.state, p.connection, stats, s.now())
		}
		s.mu.Unlock()
	}
}

func (s *QualityStore) addSampleLocked(v *outboundQualityState, c *qualityConnection, next extension.TransportQualitySample, now time.Time) {
	previous := c.previous
	c.previous = next
	b := v.bucket(now)
	if next.PacketsSent < previous.PacketsSent || next.PacketsRead < previous.PacketsRead {
		b.corrected = true
		return
	}
	sent := next.PacketsSent - previous.PacketsSent
	read := next.PacketsRead - previous.PacketsRead
	if sent == 0 && read == 0 {
		if next.PacketsLost != previous.PacketsLost || next.BytesLost != previous.BytesLost {
			b.corrected = true
			s.changed(v, now)
		}
		return
	}
	if next.SmoothedRTT > 0 && (next.SmoothedRTT != previous.SmoothedRTT || next.LatestRTT != previous.LatestRTT || next.RTTDeviation != previous.RTTDeviation) {
		b.rtt.add(now, next.SmoothedRTT, false)
		b.rtt.variation += float64(next.RTTDeviation)
	}
	if next.PacketsLost < previous.PacketsLost || next.BytesLost < previous.BytesLost || next.BytesSent < previous.BytesSent || next.PacketsLost > next.PacketsSent {
		b.corrected = true
	} else if lost := next.PacketsLost - previous.PacketsLost; sent > 0 || lost > 0 {
		// QUIC 丢包常跨 5s 桶延迟确认，只要连接总计数单调合法就如实记入当前桶，由 60s 窗口汇总后再限制比率。
		b.sent += sent
		b.lost += lost
		b.lossUpdated = now
	}
	s.changed(v, now)
}
