package router

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/xtls/xray-core/app/observatory"
)

const (
	championMinRelativeImprovement = 4
	championRelativeImprovementDiv = 7
	championMinAbsoluteImprovement = 100
	championMinFailPenaltyMs       = 50
)

const (
	ChampionQualityOff    = "off"
	ChampionQualityShadow = "shadow"
	ChampionQualitySelect = "select"
)

func ParseChampionQualityMode(mode string) (string, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	switch mode {
	case "", ChampionQualityOff:
		return ChampionQualityOff, nil
	case ChampionQualityShadow, ChampionQualitySelect:
		return mode, nil
	default:
		return "", fmt.Errorf("unknown champion qualityMode %q (want off, shadow or select)", mode)
	}
}

// ChampionSettings 保存 champion 抗抖动参数。
type ChampionSettings struct {
	CandidateObservationCount int
	PreferredObservationCount int
	HealthPingJitterScale     float64
	PreferredMaxDelayGap      time.Duration
	PreferredTag              string
	QualityMode               string
}

type championDecision struct {
	selectedTag string
	reason      string
}

// championDuelKey 只包含参与比较的分数。runtime feedback 会刷新 LastTryTime/LastSeenTime，
// 但不会产生新测量，因此时间戳不能作为“不同观测”的依据。
type championDuelKey struct {
	anchorScore     int64
	challengerTag   string
	challengerScore int64
}

// championDuel 累计“有挑战者胜出”的不同观测数。挑战者允许轮换，
// 否则两个相近的快节点交替领先时永远无法晋级。votes 记录每个晋级目标自己的票数。
type championDuel struct {
	streak int
	last   championDuelKey
	votes  map[string]int
}

// observe 把一次胜出观测计入总票数和 target 的票数；与上一次完全相同的观测不重复计数。
// 总票数达到阈值后，target 自身还要有至少一半票，避免只在最后一轮领先的候选晋级。
func (d *championDuel) observe(key championDuelKey, target string, threshold int) bool {
	if d.last != key {
		d.streak++
		d.last = key
		if d.votes == nil {
			d.votes = make(map[string]int)
		}
		d.votes[target]++
	}
	return d.streak >= threshold && d.votes[target] >= championOwnVotesRequired(threshold)
}

// championOwnVotesRequired 返回晋级目标自身至少需要的票数，即阈值的一半（向上取整）。
func championOwnVotesRequired(threshold int) int {
	return (threshold + 1) / 2
}

type championObservation struct {
	tags         []string
	settings     ChampionSettings
	statusMap    map[string]*observatory.OutboundStatus
	candidateSet map[string]struct{}
}

func defaultChampionSettings() ChampionSettings {
	return ChampionSettings{
		CandidateObservationCount: 4,
		PreferredObservationCount: 6,
		HealthPingJitterScale:     1,
		PreferredMaxDelayGap:      80 * time.Millisecond,
		QualityMode:               ChampionQualityOff,
	}
}

func (s ChampionSettings) normalized() ChampionSettings {
	defaults := defaultChampionSettings()
	if s.CandidateObservationCount <= 0 {
		s.CandidateObservationCount = defaults.CandidateObservationCount
	}
	if s.PreferredObservationCount <= 0 {
		s.PreferredObservationCount = defaults.PreferredObservationCount
	}
	// proto3 标量缺少 presence，partial settings 下的 0 语义按“沿用默认值”收口。
	if s.HealthPingJitterScale <= 0 {
		s.HealthPingJitterScale = defaults.HealthPingJitterScale
	}
	if s.PreferredMaxDelayGap <= 0 {
		s.PreferredMaxDelayGap = defaults.PreferredMaxDelayGap
	}
	s.PreferredTag = strings.TrimSpace(s.PreferredTag)
	if s.QualityMode == "" {
		s.QualityMode = ChampionQualityOff
	}
	return s
}

func newChampionObservation(tags []string, result *observatory.ObservationResult, settings ChampionSettings) *championObservation {
	statusMap := make(map[string]*observatory.OutboundStatus, len(result.Status))
	for _, status := range result.Status {
		statusMap[status.OutboundTag] = status
	}
	candidateSet := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		candidateSet[tag] = struct{}{}
	}
	return &championObservation{
		tags:         tags,
		settings:     settings.normalized(),
		statusMap:    statusMap,
		candidateSet: candidateSet,
	}
}

func (o *championObservation) preferred() (string, int64) {
	tag := o.preferredTag()
	return tag, o.delayScore(tag)
}

// preferredTag 返回当前观测下的默认首选擂主。
// 显式 preferredTag 命中候选集时优先使用，否则退回候选数组首项。
func (o *championObservation) preferredTag() string {
	if tag := o.settings.PreferredTag; tag != "" {
		if _, ok := o.candidateSet[tag]; ok {
			return tag
		}
	}
	return o.tags[0]
}

func (o *championObservation) anchor(lastTag string) (string, int64) {
	preferredTag, preferredDelay := o.preferred()
	if o.isCandidate(lastTag) {
		lastDelay := o.delayScore(lastTag)
		if lastDelay != championInfiniteDelay {
			return lastTag, lastDelay
		}
	}
	return preferredTag, preferredDelay
}

func (o *championObservation) isObservedAlive(tag string) bool {
	if o.statusMap == nil {
		return true
	}
	status, found := o.statusMap[tag]
	return found && status.Alive
}

func (o *championObservation) best() (string, int64) {
	bestTag := ""
	bestDelay := championInfiniteDelay
	bestObserved := false
	for _, tag := range o.tags {
		delay := o.delayScore(tag)
		if delay == championInfiniteDelay {
			continue
		}
		observed := o.isObservedAlive(tag)
		// 已探测存活的候选优先于未探测默认 500ms 候选；仅当无已探测存活候选时才回退未探测候选。
		if bestTag == "" || (observed && !bestObserved) || (observed == bestObserved && delay < bestDelay) {
			bestDelay = delay
			bestTag = tag
			bestObserved = observed
		}
	}
	return bestTag, bestDelay
}

func (o *championObservation) challengerWins(anchorTag string, anchorDelay int64, bestTag string, bestDelay int64) bool {
	return bestTag != "" &&
		bestTag != anchorTag &&
		o.isObservedAlive(bestTag) &&
		bestDelay < (anchorDelay*championMinRelativeImprovement/championRelativeImprovementDiv) &&
		bestDelay < (anchorDelay-championMinAbsoluteImprovement)
}

func (o *championObservation) preferredCanReclaim(preferredTag string, preferredDelay int64, anchorTag string, anchorDelay int64) bool {
	if preferredTag == "" || preferredTag == anchorTag || preferredDelay == championInfiniteDelay || !o.isObservedAlive(preferredTag) {
		return false
	}
	if preferredDelay > anchorDelay &&
		(preferredDelay-anchorDelay) >= o.settings.PreferredMaxDelayGap.Milliseconds() {
		return false
	}
	return anchorDelay > (preferredDelay * championMinRelativeImprovement / championRelativeImprovementDiv)
}

func (o *championObservation) isCandidate(tag string) bool {
	_, ok := o.candidateSet[tag]
	return ok
}

// scoreText 返回日志用的综合评分。未观测候选在算法中按默认分数参与比较，日志显示 unknown。
func (o *championObservation) scoreText(tag string) string {
	if tag == "" {
		return "none"
	}
	status, found := o.statusMap[tag]
	if !found || !o.isCandidate(tag) {
		return "unknown"
	}
	if !status.Alive {
		return "dead"
	}
	return strconv.FormatInt(o.delayScore(tag), 10)
}

func (o *championObservation) delayScore(tag string) int64 {
	status, found := o.statusMap[tag]
	if !found {
		return championDefaultDelay
	}
	return championOutboundScore(status, o.settings)
}

// championOutboundScore 返回单个 observatory 结果的综合分数；选路、切换日志和状态快照共用这一口径。
func championOutboundScore(status *observatory.OutboundStatus, settings ChampionSettings) int64 {
	if !status.Alive {
		return championInfiniteDelay
	}
	if status.HealthPing != nil {
		return championHealthPingScore(status, settings)
	}
	if status.Delay <= 0 {
		return championDefaultDelay
	}
	return status.Delay
}

func championHealthPingScore(status *observatory.OutboundStatus, settings ChampionSettings) int64 {
	score := status.Delay
	if score <= 0 {
		score = championDefaultDelay
	}
	averageMs := time.Duration(status.HealthPing.Average).Milliseconds()
	if averageMs > 0 {
		score = averageMs
	}
	deviationMs := time.Duration(status.HealthPing.Deviation).Milliseconds()
	if deviationMs > 0 {
		jitterPenalty := int64(math.Round(float64(deviationMs) * settings.HealthPingJitterScale))
		score += jitterPenalty
	}
	if status.HealthPing.All > 0 && status.HealthPing.Fail > 0 {
		failPenalty := score * status.HealthPing.Fail / status.HealthPing.All
		if failPenalty < championMinFailPenaltyMs {
			failPenalty = championMinFailPenaltyMs
		}
		score += failPenalty
	}
	if score <= 0 {
		return championDefaultDelay
	}
	return score
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
