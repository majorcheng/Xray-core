package router

import (
	"context"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xtls/xray-core/app/observatory"
	"github.com/xtls/xray-core/app/observatory/extension"
	"github.com/xtls/xray-core/app/outbound"
	"github.com/xtls/xray-core/common/serial"
	"google.golang.org/protobuf/proto"
)

// 确定性快照只测试决策规则，不模拟真实网络测量。
func championQualitySnapshot(at time.Time, delays ...time.Duration) extension.OutboundQualitySnapshot {
	s := extension.OutboundQualitySnapshot{Time: at, Epoch: at.UnixNano() / int64(extension.QualityInterval), Version: uint64(at.UnixNano())}
	for i, d := range delays {
		s.Outbounds = append(s.Outbounds, extension.OutboundQuality{
			Tag: string(rune('a' + i)), Generation: 1, State: extension.QualityAvailable, Updated: at,
			Probe: extension.QualityLatency{Mean: d, Latest: d, RecentMean: d, Samples: 20, Buckets: 4, Updated: at, FreshUntil: at.Add(time.Minute)},
		})
	}
	return s
}

func newQualityChampion() *ChampionStrategy {
	return &ChampionStrategy{ctx: context.Background(), Settings: ChampionSettings{QualityMode: ChampionQualitySelect, PreferredTag: "a"}.normalized()}
}

func TestChampionQualityThirdCandidateAndPreferredRecovery(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b", "c"}
	at := time.Unix(1000, 0)
	// 冷启动首选 a 明显更慢，仍按首选起步；更优的 c 靠普通晋级投票换上。
	if got := s.pickQuality(tags, championQualitySnapshot(at, 300*time.Millisecond, 100*time.Millisecond, 200*time.Millisecond)); got != "a" {
		t.Fatalf("initial preferred=%s", got)
	}
	withLogCapture(t, func(logs *captureLogHandler) {
		for step := 1; step <= 6; step++ {
			snapshot := championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 300*time.Millisecond, 100*time.Millisecond, 50*time.Millisecond)
			want := "a"
			if step == 6 {
				want = "c"
			}
			if got := s.pickQuality(tags, snapshot); got != want {
				t.Fatalf("step %d got %s, want %s", step, got, want)
			}
		}
		requireLogContains(t, logs, "reason=quality_promoted", "new_tag=c", "wins=4", "transport_rtt_ms=unknown")
	})
	for step := 7; step <= 16; step++ {
		// preferred 已恢复成功，但仍明显较差，不应回切。
		if got := s.pickQuality(tags, championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 100*time.Millisecond, 150*time.Millisecond, 50*time.Millisecond)); got != "c" {
			t.Fatalf("recovery alone reclaimed preferred: %s", got)
		}
	}
	for step := 17; step <= 23; step++ {
		want := "c"
		if step == 23 {
			want = "a"
		}
		if got := s.pickQuality(tags, championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 58*time.Millisecond, 150*time.Millisecond, 50*time.Millisecond)); got != want {
			t.Fatalf("preferred near step %d got %s want %s", step, got, want)
		}
	}
}

// 冷启动首选驻留不能阻挠明显更好的线路：差距超过晋级门槛时普通晋级投票照常换上。
func TestChampionQualityPreferredColdStartYieldsToQualifiedBest(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b", "c"}
	at := time.Unix(1000, 0)
	if got := s.pickQuality(tags, championQualitySnapshot(at, 200*time.Millisecond, 100*time.Millisecond, 200*time.Millisecond)); got != "a" || s.qualityState.reason != "quality_initial_preferred" {
		t.Fatalf("cold start got %s reason=%s", got, s.qualityState.reason)
	}
	for step := 1; step <= 6; step++ {
		// b 比首选 a 快 100ms，超过 15% 晋级门槛；凑齐票数且冷却结束后换上。
		want := "a"
		if step == 6 {
			want = "b"
		}
		if got := s.pickQuality(tags, championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 200*time.Millisecond, 100*time.Millisecond, 200*time.Millisecond)); got != want {
			t.Fatalf("step %d got %s want %s (wins=%d)", step, got, want, s.qualityState.wins)
		}
	}
}

// 复现线上首轮数据：首选 415.83ms、另一条 373.88ms（比值与稳态 200/175 一致），冷启动仍驻留首选。
func TestChampionQualityColdStartKeepsPreferredOnFirstRoundNoise(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b"}
	at := time.Unix(1000, 0)
	if got := s.pickQuality(tags, championQualitySnapshot(at, 415830*time.Microsecond, 373880*time.Microsecond)); got != "a" || s.qualityState.reason != "quality_initial_preferred" {
		t.Fatalf("first round: got %s reason=%s", got, s.qualityState.reason)
	}
	for step := 1; step <= 8; step++ {
		// 稳态差距 25ms 不到 15% 晋级门槛，首选保持。
		if got := s.pickQuality(tags, championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 200*time.Millisecond, 175*time.Millisecond)); got != "a" {
			t.Fatalf("steady step %d switched to %s", step, got)
		}
	}
}

// 首选可靠性等级更差时不驻留首选。
func TestChampionQualityColdStartSkipsDegradedPreferred(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b"}
	at := time.Unix(1000, 0)
	snapshot := championQualitySnapshot(at, 100*time.Millisecond, 120*time.Millisecond)
	snapshot.Outbounds[0].Probe.Failures, snapshot.Outbounds[0].Probe.RecentFailures = 2, 1
	if got := s.pickQuality(tags, snapshot); got != "b" || s.qualityState.reason != "quality_initial_best" {
		t.Fatalf("degraded preferred: got %s reason=%s", got, s.qualityState.reason)
	}
}

// 故障切换后首选恢复也不直接回切：恢复只重新获得候选资格，仍按稳态门槛决定。
func TestChampionQualityPreferredRecoveryAfterFailoverWaitsForThreshold(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b"}
	at := time.Unix(1000, 0)
	if got := s.pickQuality(tags, championQualitySnapshot(at, 200*time.Millisecond, 175*time.Millisecond)); got != "a" {
		t.Fatalf("initial=%s", got)
	}
	down := championQualitySnapshot(at.Add(extension.QualityInterval), 200*time.Millisecond, 175*time.Millisecond)
	down.Outbounds[0].State = extension.QualityUnavailable
	if got := s.pickQuality(tags, down); got != "b" {
		t.Fatalf("failover=%s", got)
	}
	for step := 2; step <= 10; step++ {
		if got := s.pickQuality(tags, championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 200*time.Millisecond, 175*time.Millisecond)); got != "b" {
			t.Fatalf("recovered preferred reclaimed at step %d: %s", step, got)
		}
	}
}

func TestChampionQualityConcurrentAndStaleSnapshots(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b"}
	at := time.Unix(1000, 0)
	s.pickQuality(tags, championQualitySnapshot(at, 100*time.Millisecond, 200*time.Millisecond))
	snapshot := championQualitySnapshot(at.Add(extension.QualityInterval), 100*time.Millisecond, 50*time.Millisecond)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Go(func() {
			if got := s.pickQuality(tags, snapshot); got != "a" {
				t.Errorf("same snapshot changed selection: %s", got)
			}
		})
	}
	wg.Wait()
	if s.qualityState.wins != 1 {
		t.Fatalf("duplicate snapshot votes=%d", s.qualityState.wins)
	}
	stale := snapshot
	for step := 2; step <= 6; step++ {
		s.pickQuality(tags, championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 100*time.Millisecond, 50*time.Millisecond))
	}
	if got := s.pickQuality(tags, stale); got != "b" {
		t.Fatalf("stale snapshot overwrote champion: %s", got)
	}
	if got := s.pickQuality([]string{"a"}, stale); got != "" {
		t.Fatalf("returned tag outside candidate set: %s", got)
	}
}

func TestChampionQualityUnknownFailoverAndMissingEvidence(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b"}
	at := time.Unix(1000, 0)
	unknown := extension.OutboundQualitySnapshot{Time: at, Epoch: 200, Version: 1}
	if got := s.pickQuality(tags, unknown); got != "a" {
		t.Fatalf("unverified startup=%s", got)
	}
	if !s.qualityState.tentative {
		t.Fatal("unknown startup claimed verified quality")
	}
	lastSwitch := s.qualityState.lastSwitch
	s.pickQuality(tags, unknown)
	if !lastSwitch.Equal(s.qualityState.lastSwitch) {
		t.Fatal("duplicate unknown snapshot reset cooldown")
	}
	snapshot := championQualitySnapshot(at.Add(extension.QualityInterval), 100*time.Millisecond, 120*time.Millisecond)
	s.pickQuality(tags, snapshot)
	// 明确故障允许同 epoch 快速切换。
	snapshot.Version++
	snapshot.Outbounds[0].State = extension.QualityUnavailable
	if got := s.pickQuality(tags, snapshot); got != "b" {
		t.Fatalf("failure did not bypass cooldown: %s", got)
	}
	snapshot = championQualitySnapshot(at.Add(2*extension.QualityInterval), 20*time.Millisecond)
	if got := s.pickQuality(tags, snapshot); got != "b" {
		t.Fatalf("missing current observation triggered switch: %s", got)
	}
	snapshot = championQualitySnapshot(at.Add(3*extension.QualityInterval), 50*time.Millisecond, 60*time.Millisecond)
	for i := range snapshot.Outbounds {
		snapshot.Outbounds[i].State = extension.QualityRecovering
	}
	if got := s.pickQuality(tags, snapshot); got != "" {
		t.Fatalf("all recovering should defer to fallback: %s", got)
	}
}

func TestChampionQualitySustainedLossAndRecoveredSpike(t *testing.T) {
	for _, sustained := range []bool{false, true} {
		t.Run(map[bool]string{false: "spike", true: "sustained"}[sustained], func(t *testing.T) {
			s := newQualityChampion()
			tags := []string{"a", "b"}
			at := time.Unix(1000, 0)
			s.pickQuality(tags, championQualitySnapshot(at, 100*time.Millisecond, 120*time.Millisecond))
			for step := 1; step <= 8; step++ {
				snapshot := championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 100*time.Millisecond, 120*time.Millisecond)
				lost := uint64(0)
				if sustained || step == 1 {
					lost = 10
				}
				snapshot.Outbounds[0].Loss = extension.QualityLoss{Sent: 1000, Lost: 50, Buckets: 6, Updated: snapshot.Time, RecentSent: 200, RecentLost: lost}
				s.pickQuality(tags, snapshot)
			}
			want := "a"
			if sustained {
				want = "b"
			}
			if s.qualityState.current != want {
				t.Fatalf("sustained=%v got %s want %s", sustained, s.qualityState.current, want)
			}
		})
	}
}

func TestChampionQualityCostsAndReliability(t *testing.T) {
	at := time.Unix(1000, 0)
	settings := defaultChampionSettings()
	q := championQualitySnapshot(at, 100*time.Millisecond).Outbounds[0]
	unknown := makeChampionQualityCandidate(extension.OutboundQuality{}, at, settings)
	if unknown.known || !math.IsInf(unknown.score, 1) {
		t.Fatal("unknown quality manufactured a delay")
	}
	q.Loss = extension.QualityLoss{Sent: 49, Lost: 10, Buckets: 3, Updated: at, RecentSent: 49, RecentLost: 10}
	if makeChampionQualityCandidate(q, at, settings).lossCost != 0 {
		t.Fatal("insufficient loss sample penalized")
	}
	q.Loss.Sent = 1000
	q.Loss.Lost = 50
	q.Loss.RecentSent = 100
	q.Loss.RecentLost = 5
	q.Probe.Failures = 2
	q.Probe.RecentFailures = 1
	c := makeChampionQualityCandidate(q, at, settings)
	if c.score != c.probeCost+c.runtimeCost+math.Max(c.failureCost, c.lossCost) || c.rank != 1 {
		t.Fatalf("cost/reliability mismatch: %+v", c)
	}
	q.Loss.Corrected = true
	if makeChampionQualityCandidate(q, at, settings).lossCost >= c.lossCost {
		t.Fatal("corrected loss retained full confidence")
	}
	q.Loss = extension.QualityLoss{}
	q.Probe.Failures = 0
	q.Probe.RecentFailures = 0
	q.RTT = extension.QualityLatency{Mean: 50 * time.Millisecond, RecentMean: 50 * time.Millisecond, Baseline: 50 * time.Millisecond, BaselineDeviation: time.Millisecond, Deviation: 30 * time.Millisecond, RecentDeviation: 30 * time.Millisecond, Samples: 10, Buckets: 3, Updated: at, FreshUntil: at.Add(time.Minute)}
	if makeChampionQualityCandidate(q, at, settings).runtimeCost <= 0 {
		t.Fatal("transport jitter increase was ignored")
	}
}

func TestChampionQualityAlternatingChallengersPromote(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b", "c"}
	at := time.Unix(1000, 0)
	if got := s.pickQuality(tags, championQualitySnapshot(at, 100*time.Millisecond, 200*time.Millisecond, 200*time.Millisecond)); got != "a" {
		t.Fatalf("initial champion=%s", got)
	}
	for step := 1; step <= 6; step++ {
		// b 与 c 交替领先，但每一轮都有候选明显优于现任。
		b, c := 100*time.Millisecond, 110*time.Millisecond
		if step%2 == 0 {
			b, c = c, b
		}
		want := "a"
		if step == 6 {
			want = "c"
		}
		snapshot := championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 300*time.Millisecond, b, c)
		if got := s.pickQuality(tags, snapshot); got != want {
			t.Fatalf("step %d got %s want %s (wins=%d)", step, got, want, s.qualityState.wins)
		}
	}
}

func TestChampionQualityRotatingChallengerNeedsNewEvidence(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b", "c"}
	at := time.Unix(1000, 0)
	s.pickQuality(tags, championQualitySnapshot(at, 100*time.Millisecond, 200*time.Millisecond, 200*time.Millisecond))
	bEvidence := at.Add(extension.QualityInterval)
	for step := 1; step <= 3; step++ {
		// b 与 c 交替成为挑战者；b 只在第一步有新探测，轮换回 b 时不能复用已计票的证据。
		b, c := 100*time.Millisecond, 110*time.Millisecond
		if step%2 == 0 {
			b, c = c, b
		}
		snapshot := championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 300*time.Millisecond, b, c)
		snapshot.Outbounds[1].Probe.Updated = bEvidence
		s.pickQuality(tags, snapshot)
	}
	if state := s.qualityState; state.challenger != "b" || state.wins != 2 || state.challengerWins != 1 {
		t.Fatalf("returning challenger reused counted evidence: challenger=%s wins=%d challenger_wins=%d",
			state.challenger, state.wins, state.challengerWins)
	}
}

func TestChampionQualityEphemeralChallengerNotPromoted(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b", "c"}
	at := time.Unix(1000, 0)
	s.pickQuality(tags, championQualitySnapshot(at, 100*time.Millisecond, 200*time.Millisecond, 400*time.Millisecond))
	withLogCapture(t, func(logs *captureLogHandler) {
		for step := 1; step <= 7; step++ {
			// b 持续明显更好；c 只在冷却到期的那一轮领先，它自己只有一票，不能兑现 b 攒下的票。
			c := 400 * time.Millisecond
			if step == 6 {
				c = 50 * time.Millisecond
			}
			want := "a"
			if step == 7 {
				want = "b"
			}
			snapshot := championQualitySnapshot(at.Add(time.Duration(step)*extension.QualityInterval), 300*time.Millisecond, 100*time.Millisecond, c)
			if got := s.pickQuality(tags, snapshot); got != want {
				t.Fatalf("step %d got %s want %s", step, got, want)
			}
			if step == 6 {
				if st := s.championStatus(tags); st.Challenger != "c" || st.ChallengerWins != 1 || st.ChallengerRequiredWins != 2 {
					t.Fatalf("status hides challenger votes: %+v", st)
				}
			}
		}
		requireLogLine(t, logs, "reason=quality_observing", "challenger=c",
			"wins=4 required_wins=4 challenger_wins=1 challenger_required_wins=2")
	})
}

func TestChampionQualityClockBackwardStillFailsOver(t *testing.T) {
	s := newQualityChampion()
	tags := []string{"a", "b"}
	at := time.Unix(1000, 0)
	if got := s.pickQuality(tags, championQualitySnapshot(at, 100*time.Millisecond, 200*time.Millisecond)); got != "a" {
		t.Fatalf("initial champion=%s", got)
	}
	// 墙钟回拨一分钟，但 store 序号继续递增；故障必须照常切换。
	back := championQualitySnapshot(at.Add(-time.Minute), 100*time.Millisecond, 200*time.Millisecond)
	back.Version = s.qualityState.lastVersion + 1
	back.Outbounds[0].State = extension.QualityUnavailable
	if got := s.pickQuality(tags, back); got != "b" {
		t.Fatalf("clock rollback froze failover: %s", got)
	}
	// 序号相同但周期更早的快照来自并发读取，仍按过期处理。
	older := championQualitySnapshot(at.Add(-2*time.Minute), 100*time.Millisecond, 200*time.Millisecond)
	older.Version = back.Version
	older.Outbounds[1].State = extension.QualityUnavailable
	if got := s.pickQuality(tags, older); got != "b" {
		t.Fatalf("older epoch with same version overwrote champion: %s", got)
	}
}

func TestChampionQualityLogFormat(t *testing.T) {
	s := newQualityChampion()
	s.BalancerTag = "auto"
	tags := []string{"a", "b"}
	at := time.Unix(1000, 0)
	withLogCapture(t, func(logs *captureLogHandler) {
		s.pickQuality(tags, championQualitySnapshot(at, 100*time.Millisecond, 200*time.Millisecond))
		requireLogLine(t, logs, "[Warning]",
			"champion quality balancer=auto mode=select reason=quality_initial_best old_tag=none new_tag=a",
			"old_score_ms=none", "old_state=none", "old_last_failure=none", "old_reliability_rank=none",
			"old_components_ms[P,D,F,L]=none", "probe_updated="+qualityTimeText(at), "rtt_updated=none",
			"loss_updated=none", "evidence_at="+qualityTimeText(at), "cooldown_remaining=30s")
		next := championQualitySnapshot(at.Add(extension.QualityInterval), 100*time.Millisecond, 200*time.Millisecond)
		next.Outbounds[0].State = extension.QualityUnavailable
		next.Outbounds[0].Reason = "dial tcp: i/o timeout"
		s.pickQuality(tags, next)
		requireLogLine(t, logs, "[Warning]", "reason=quality_failover old_tag=a new_tag=b",
			"old_state=unavailable", `old_last_failure="dial tcp: i/o timeout"`, "old_reliability_rank=2",
			"old_components_ms[P,D,F,L]=unknown")
		if out := logs.text(); strings.Contains(out, "0001-01-01") || strings.Contains(out, " m=+") {
			t.Fatalf("log contains unparsable time: %s", out)
		}
	})
}

type championQualityProvider struct {
	staticObservatory
	snapshot extension.OutboundQualitySnapshot
	reads    int
}

func (*championQualityProvider) EnableOutboundQuality() {}
func (*championQualityProvider) NewOutboundQualityReporter(string) extension.OutboundQualityReporter {
	return nil
}

func (p *championQualityProvider) GetOutboundQuality() extension.OutboundQualitySnapshot {
	p.reads++
	return p.snapshot
}

func TestChampionQualityModesAndProto(t *testing.T) {
	for _, mode := range []string{ChampionQualityOff, ChampionQualityShadow, ChampionQualitySelect} {
		t.Run(mode, func(t *testing.T) {
			config := &StrategyChampionConfig{QualityMode: mode}
			data, err := proto.Marshal(config)
			if err != nil {
				t.Fatal(err)
			}
			decoded := new(StrategyChampionConfig)
			if err = proto.Unmarshal(data, decoded); err != nil {
				t.Fatal(err)
			}
			balancer, err := (&BalancingRule{Strategy: "champion", StrategySettings: serial.ToTypedMessage(decoded)}).Build(context.Background(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			s := balancer.strategy.(*ChampionStrategy)
			s.ctx = context.Background()
			p := &championQualityProvider{staticObservatory: staticObservatory{status: []*observatory.OutboundStatus{{OutboundTag: "a", Alive: true, Delay: 50}, {OutboundTag: "b", Alive: true, Delay: 150}}}, snapshot: championQualitySnapshot(time.Unix(1000, 0), 300*time.Millisecond, 50*time.Millisecond)}
			s.quality = p
			s.observatory = p
			want := "a"
			if mode == ChampionQualitySelect {
				want = "b"
			}
			if got := s.PickOutbound([]string{"a", "b"}); got != want {
				t.Fatalf("mode=%s got %s want %s", mode, got, want)
			}
			if mode == ChampionQualityOff && p.reads != 0 {
				t.Fatal("off mode collected quality")
			}
			if mode == ChampionQualityShadow && s.lastTag != "a" {
				t.Fatal("shadow changed actual selection")
			}
		})
	}
	if _, err := (&BalancingRule{Strategy: "champion", StrategySettings: serial.ToTypedMessage(&StrategyChampionConfig{QualityMode: "typo"})}).Build(context.Background(), nil, nil); err == nil {
		t.Fatal("invalid protobuf mode accepted")
	}
}

func TestChampionStatusSnapshot(t *testing.T) {
	s := newQualityChampion()
	p := &championQualityProvider{snapshot: championQualitySnapshot(time.Unix(1000, 0), 120*time.Millisecond, 80*time.Millisecond)}
	p.snapshot.Outbounds[1].Loss = extension.QualityLoss{Sent: 1000, Lost: 10, Buckets: 4, Updated: p.snapshot.Time}
	s.quality = p
	s.PickOutbound([]string{"a", "b"})
	status := s.championStatus([]string{"a", "b"})
	if status.Mode != ChampionQualitySelect || status.Current != "a" || status.QualityCurrent != "a" {
		t.Fatalf("unexpected champion status: %+v", status)
	}
	if status.CandidateCount != 2 || len(status.Candidates) != 2 || status.Candidates[1].ScoreMs == nil {
		t.Fatalf("candidate quality details missing: %+v", status)
	}
	if !status.Candidates[1].LossKnown || status.Candidates[1].LossSent != 1000 || status.Candidates[1].LossEstimated != 10 {
		t.Fatalf("candidate loss details missing: %+v", status.Candidates[1])
	}
}

func TestChampionStatusLegacyScoreUsesComposite(t *testing.T) {
	s := &ChampionStrategy{ctx: context.Background(), Settings: ChampionSettings{}.normalized(), observatory: &staticObservatory{
		status: []*observatory.OutboundStatus{{
			OutboundTag: "a", Alive: true, Delay: 100,
			HealthPing: &observatory.HealthPingMeasurementResult{Average: 200 * int64(time.Millisecond), All: 10},
		}},
	}}
	c := s.championStatus([]string{"a"}).Candidates[0]
	// score_ms 与切换日志同为综合分数；原始 Delay 只在 legacy_delay_ms 中出现。
	if c.ScoreMs == nil || *c.ScoreMs != 200 || c.LegacyDelayMs == nil || *c.LegacyDelayMs != 100 {
		t.Fatalf("unexpected legacy candidate status: %+v", c)
	}
}

type championStatusManager struct {
	outbound.Manager
	tags []string
}

func (m *championStatusManager) Select([]string) []string { return append([]string(nil), m.tags...) }

func TestRouterChampionStatusSnapshot(t *testing.T) {
	s := newQualityChampion()
	p := &championQualityProvider{snapshot: championQualitySnapshot(time.Unix(1000, 0), 120*time.Millisecond, 80*time.Millisecond)}
	s.quality = p
	s.PickOutbound([]string{"a", "b"})
	balancers := map[string]*Balancer{
		"out_us": {strategy: s, ohm: &championStatusManager{tags: []string{"a", "b"}}},
	}
	r := &Router{}
	r.balancers.Store(&balancers)
	result, ok := r.GetChampionStatus().(map[string]ChampionStatus)
	if !ok || result["out_us"].Current != "a" || len(result["out_us"].Candidates) != 2 {
		t.Fatalf("unexpected router champion status: %#v", result)
	}
}

func BenchmarkChampionQualityPick(b *testing.B) {
	for _, mode := range []string{ChampionQualityOff, ChampionQualitySelect} {
		b.Run(mode, func(b *testing.B) {
			delays := make([]time.Duration, 16)
			tags := make([]string, 16)
			p := &championQualityProvider{}
			for i := range delays {
				delays[i] = 100 * time.Millisecond
				tags[i] = string(rune('a' + i))
				p.status = append(p.status, &observatory.OutboundStatus{OutboundTag: tags[i], Alive: true, Delay: 100, LastTryTime: 1})
			}
			p.snapshot = championQualitySnapshot(time.Unix(1000, 0), delays...)
			s := newQualityChampion()
			s.Settings.QualityMode = mode
			s.observatory = p
			s.quality = p
			s.PickOutbound(tags)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				s.PickOutbound(tags)
			}
		})
	}
}
