package router

import (
	"context"
	"testing"
	"time"

	"github.com/xtls/xray-core/app/observatory"
	"github.com/xtls/xray-core/app/outbound"
	"github.com/xtls/xray-core/common/serial"
)

type stubOutboundHandler struct {
	outbound.Handler
	tag string
}

func (h *stubOutboundHandler) Tag() string { return h.tag }

type reloadOutboundManager struct {
	outbound.Manager
	tags []string
}

func (m *reloadOutboundManager) Select([]string) []string {
	return append([]string(nil), m.tags...)
}

func (m *reloadOutboundManager) GetHandler(tag string) outbound.Handler {
	for _, item := range m.tags {
		if item == tag {
			return &stubOutboundHandler{tag: tag}
		}
	}
	return nil
}

func TestChampionQualitySparseRequestsAccumulateVotesAndExpireAfterIdleLimit(t *testing.T) {
	s, base := newSettledQualityChampion(t)
	tags := []string{"a", "b"}

	// 每 30s 才有一次请求（>10s 但 <= max(60s, probeTTL=68s)），仍应正常累计 4 票晋级。
	for i := 0; i < 4; i++ {
		now := base.Add(time.Duration(i) * 30 * time.Second)
		snapshot := championQualitySnapshot(now, 320*time.Millisecond, 210*time.Millisecond)
		setQualityProbe(&snapshot, 0, 320*time.Millisecond, 0, 320*time.Millisecond, now)
		setQualityProbe(&snapshot, 1, 210*time.Millisecond, 0, 210*time.Millisecond, now)
		got := s.pickQuality(tags, snapshot)
		want := "a"
		if i == 3 {
			want = "b"
		}
		if got != want {
			t.Fatalf("sparse step %d got %s want %s (wins=%d)", i, got, want, s.qualityState.wins)
		}
	}

	// 超过空闲上限（68s）后，先前未完成的投票应被清空，不能跨长空闲继承。
	s2, base2 := newSettledQualityChampion(t)
	for i := 0; i < 2; i++ {
		now := base2.Add(time.Duration(i) * 30 * time.Second)
		snapshot := championQualitySnapshot(now, 320*time.Millisecond, 210*time.Millisecond)
		setQualityProbe(&snapshot, 0, 320*time.Millisecond, 0, 320*time.Millisecond, now)
		setQualityProbe(&snapshot, 1, 210*time.Millisecond, 0, 210*time.Millisecond, now)
		if got := s2.pickQuality(tags, snapshot); got != "a" {
			t.Fatalf("warm vote %d switched early: %s", i, got)
		}
	}
	if s2.qualityState.wins != 2 {
		t.Fatalf("expected 2 accumulated wins, got %d", s2.qualityState.wins)
	}
	afterIdle := base2.Add(30*time.Second + 90*time.Second)
	snapshot := championQualitySnapshot(afterIdle, 320*time.Millisecond, 210*time.Millisecond)
	setQualityProbe(&snapshot, 0, 320*time.Millisecond, 0, 320*time.Millisecond, afterIdle)
	setQualityProbe(&snapshot, 1, 210*time.Millisecond, 0, 210*time.Millisecond, afterIdle)
	if got := s2.pickQuality(tags, snapshot); got != "a" {
		t.Fatalf("expected idle reset to prevent immediate promotion, got %s", got)
	}
	if s2.qualityState.wins != 1 {
		t.Fatalf("expected wins to restart at 1 after idle reset, got %d", s2.qualityState.wins)
	}
}

func TestChampionQualityProbeFailureDoesNotPopulateRuntimeEvidence(t *testing.T) {
	s, base := newSettledQualityChampion(t)
	snapshot := championQualitySnapshot(base, 215*time.Millisecond, 236*time.Millisecond)
	snapshot.Outbounds[0].Probe.Samples = 4
	snapshot.Outbounds[0].Probe.Failures = 1
	snapshot.Outbounds[0].Probe.Updated = base
	snapshot.Outbounds[0].Probe.FreshUntil = base.Add(qualityTestProbeTTL)
	snapshot.Outbounds[1].Probe.Updated = base
	snapshot.Outbounds[1].Probe.FreshUntil = base.Add(qualityTestProbeTTL)

	candA := makeChampionQualityCandidate(snapshot.Outbounds[0], base, s.Settings)
	if !candA.runtimeEvidence.IsZero() {
		t.Fatalf("probe failure must not populate runtimeEvidence, got %v", candA.runtimeEvidence)
	}
	// 单次探测失败不应同时产生 runtime + probe 双票。
	if got := s.pickQuality([]string{"a", "b"}, snapshot); got != "a" {
		t.Fatalf("single probe failure promoted immediately: %s", got)
	}
	if s.qualityState.wins > 1 {
		t.Fatalf("single probe failure double-counted votes: wins=%d", s.qualityState.wins)
	}
}

func TestChampionQualityChronicJitteryChampionPromotesSteadyChallenger(t *testing.T) {
	s, base := newSettledQualityChampion(t)
	s.Settings.HealthPingJitterScale = 1.5
	tags := []string{"a", "b"}

	// 现任 a 在 145ms/235ms 间持续抖动（均值 190ms、偏差 45ms、scale=1.5 综合分 257.5ms），
	// 挑战者 b 稳定 205ms；尽管 235ms/145ms 交替，b 仍应在慢样本轮持续计票并最终晋级。
	promoted := false
	for i := 0; i < 10; i++ {
		now := base.Add(time.Duration(i) * 30 * time.Second)
		latest := 235 * time.Millisecond
		if i%2 == 1 {
			latest = 145 * time.Millisecond
		}
		snapshot := championQualitySnapshot(now, latest, 205*time.Millisecond)
		setQualityProbe(&snapshot, 0, 190*time.Millisecond, 45*time.Millisecond, latest, now)
		setQualityProbe(&snapshot, 1, 205*time.Millisecond, 0, 205*time.Millisecond, now)
		if got := s.pickQuality(tags, snapshot); got == "b" {
			promoted = true
			break
		}
	}
	if !promoted {
		t.Fatalf("expected steady challenger to promote over chronically jittery champion, wins=%d", s.qualityState.wins)
	}
}

func TestReloadRulesReplacePreservesChampionStateAndOverride(t *testing.T) {
	ohm := &reloadOutboundManager{tags: []string{"a", "b"}}
	obs := &staticObservatory{
		status: []*observatory.OutboundStatus{
			{OutboundTag: "a", Alive: true, Delay: 300, LastSeenTime: 100},
			{OutboundTag: "b", Alive: true, Delay: 100, LastSeenTime: 100},
		},
	}
	r := newReloadRulesTestRouter()
	r.ctx = context.Background()
	r.ohm = ohm
	r.observer = obs

	cfg := &Config{
		BalancingRule: []*BalancingRule{{
			Tag:              "bal",
			OutboundSelector: []string{"a", "b"},
			Strategy:         "champion",
			StrategySettings: serial.ToTypedMessage(&StrategyChampionConfig{
				PreferredTag: "b",
				QualityMode:  ChampionQualityOff,
			}),
		}},
	}
	if err := r.ReloadRules(cfg, false); err != nil {
		t.Fatalf("initial reload failed: %v", err)
	}
	b1, ok := r.balancer("bal")
	if !ok {
		t.Fatal("missing balancer bal")
	}
	if picked, err := b1.PickOutbound(); err != nil || picked != "b" {
		t.Fatalf("initial pick=%q err=%v want b", picked, err)
	}
	if err := r.SetOverrideTarget("bal", "a"); err != nil {
		t.Fatalf("set override failed: %v", err)
	}

	if err := r.ReloadRules(cfg, false); err != nil {
		t.Fatalf("second reload failed: %v", err)
	}
	gotOverride, err := r.GetOverrideTarget("bal")
	if err != nil || gotOverride != "a" {
		t.Fatalf("override not preserved after reload: got=%q err=%v", gotOverride, err)
	}
	b2, ok := r.balancer("bal")
	if !ok {
		t.Fatal("missing reloaded balancer bal")
	}
	cs := b2.strategy.(*ChampionStrategy)
	if cs.lastTag != "b" {
		t.Fatalf("champion active tag not inherited after reload: got=%q want b", cs.lastTag)
	}
}

func TestChampionGetPrincipleTargetReadOnlyAndActive(t *testing.T) {
	s := newQualityChampion()
	s.Settings.PreferredTag = ""
	s.quality = &championQualityProvider{
		snapshot: championQualitySnapshot(time.Unix(1000, 0), 220*time.Millisecond, 120*time.Millisecond),
	}

	preview := s.GetPrincipleTarget([]string{"a", "b"})
	if len(preview) != 1 || preview[0] != "b" {
		t.Fatalf("expected preview target [b], got %v", preview)
	}
	if s.lastTag != "" || s.qualityState.initialized {
		t.Fatalf("GetPrincipleTarget must stay read-only, got lastTag=%q initialized=%v", s.lastTag, s.qualityState.initialized)
	}

	if got := s.PickOutbound([]string{"a", "b"}); got != "b" {
		t.Fatalf("PickOutbound got %q want b", got)
	}
	active := s.GetPrincipleTarget([]string{"a", "b"})
	if len(active) != 1 || active[0] != "b" {
		t.Fatalf("expected active principle target [b], got %v", active)
	}
}

func TestRouterChampionStatusExposesOverride(t *testing.T) {
	s := newQualityChampion()
	p := &championQualityProvider{snapshot: championQualitySnapshot(time.Unix(1000, 0), 120*time.Millisecond, 80*time.Millisecond)}
	s.quality = p
	s.PickOutbound([]string{"a", "b"})

	bal := &Balancer{strategy: s, ohm: &championStatusManager{tags: []string{"a", "b"}}}
	bal.override.Put("b")
	balancers := map[string]*Balancer{"out_us": bal}
	r := &Router{}
	r.balancers.Store(&balancers)

	result, ok := r.GetChampionStatus().(map[string]ChampionStatus)
	if !ok {
		t.Fatalf("unexpected champion status type: %T", r.GetChampionStatus())
	}
	st := result["out_us"]
	if st.Current != "b" || st.Override != "b" || st.StrategyCurrent != "a" {
		t.Fatalf("unexpected override status: current=%q override=%q strategy_current=%q", st.Current, st.Override, st.StrategyCurrent)
	}
}

func TestChampionLegacyUnobservedCandidateCannotBeatObservedAlive(t *testing.T) {
	obs := &staticObservatory{
		status: []*observatory.OutboundStatus{
			{OutboundTag: "a", Alive: true, Delay: 800, LastSeenTime: 100},
		},
	}
	s := &ChampionStrategy{
		ctx:         context.Background(),
		observatory: obs,
		Settings:    ChampionSettings{QualityMode: ChampionQualityOff}.normalized(),
	}

	// b 未被观测（默认 500ms），不能击败已观测存活但时延 800ms 的 a。
	if got := s.PickOutbound([]string{"a", "b"}); got != "a" {
		t.Fatalf("unobserved candidate beat observed alive outbound: got %q want a", got)
	}
	for i := 0; i < 6; i++ {
		obs.status[0].LastSeenTime = int64(101 + i)
		if got := s.PickOutbound([]string{"a", "b"}); got != "a" {
			t.Fatalf("unobserved candidate challenged observed alive outbound at round %d: got %q", i, got)
		}
	}

	// preferred 接管挑战槽时，championDuelKey 必须绑定 preferred 自身分值而不是 best 分值。
	obs2 := &staticObservatory{
		status: []*observatory.OutboundStatus{
			{OutboundTag: "cur", Alive: true, Delay: 500, LastSeenTime: 100},
			{OutboundTag: "pref", Alive: true, Delay: 110, LastSeenTime: 100},
			{OutboundTag: "fast", Alive: true, Delay: 100, LastSeenTime: 100},
		},
	}
	s2 := &ChampionStrategy{
		ctx:         context.Background(),
		observatory: obs2,
		lastTag:     "cur",
		Settings: ChampionSettings{
			QualityMode:               ChampionQualityOff,
			PreferredTag:              "pref",
			PreferredMaxDelayGap:      25 * time.Millisecond,
			PreferredObservationCount: 2,
		}.normalized(),
	}
	if got := s2.PickOutbound([]string{"cur", "pref", "fast"}); got != "cur" {
		t.Fatalf("expected cur to stay during first preferred observation, got %q", got)
	}
	if s2.challenge.last.challengerTag != "pref" || s2.challenge.last.challengerScore != 110 {
		t.Fatalf("expected duel key to bind preferred score 110, got %+v", s2.challenge)
	}
}

func TestBalancingRuleRoundRobinAndRandomFilterDeadWithoutFallback(t *testing.T) {
	ohm := &reloadOutboundManager{tags: []string{"a", "b"}}
	obs := &staticObservatory{
		status: []*observatory.OutboundStatus{
			{OutboundTag: "a", Alive: false, Delay: 99999999},
			{OutboundTag: "b", Alive: true, Delay: 50},
		},
	}
	for _, strategy := range []string{"roundrobin", "random"} {
		t.Run(strategy, func(t *testing.T) {
			br := &BalancingRule{Tag: "bal", OutboundSelector: []string{"a", "b"}, Strategy: strategy}
			bal, err := br.Build(context.Background(), ohm, obs)
			if err != nil {
				t.Fatalf("build %s failed: %v", strategy, err)
			}
			for i := 0; i < 6; i++ {
				if got, err := bal.PickOutbound(); err != nil || got != "b" {
					t.Fatalf("%s picked dead outbound: got=%q err=%v", strategy, got, err)
				}
			}

			// 全部节点不可用且无 fallbackTag 时退回全候选列表，避免返回空标签。
			obs.status[1].Alive = false
			got, err := bal.PickOutbound()
			if err != nil || (got != "a" && got != "b") {
				t.Fatalf("%s all-dead without fallback returned got=%q err=%v", strategy, got, err)
			}
			obs.status[1].Alive = true
		})
	}
}
