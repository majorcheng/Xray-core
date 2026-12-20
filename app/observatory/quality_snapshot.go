package observatory

import (
	"sort"
	"time"

	"github.com/xtls/xray-core/app/observatory/extension"
)

func (s *QualityStore) Snapshot() extension.OutboundQualitySnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	epoch := qualityEpoch(now)
	if !s.cacheDirty && s.cached.Epoch == epoch && now.Before(s.cacheUntil) && !s.cached.Time.IsZero() {
		// 复用同周期聚合数据，但刷新返回时间戳为当前时间，避免跨消费者缓存造成评估时间滞后。
		cached := s.cached
		cached.Time = now
		return cached
	}
	cacheUntil := qualityEpochEnd(now)
	result := extension.OutboundQualitySnapshot{Time: now, Epoch: epoch, Version: s.sequence}
	for tag, v := range s.states {
		q, nextDeadline := snapshotOutboundLocked(tag, v, now, epoch, cacheUntil)
		cacheUntil = nextDeadline
		result.Outbounds = append(result.Outbounds, q)
	}
	s.cached, s.cacheDirty, s.cacheUntil = result, false, cacheUntil
	return result
}

func snapshotOutboundLocked(tag string, v *outboundQualityState, now time.Time, epoch int64, cacheUntil time.Time) (extension.OutboundQuality, time.Time) {
	q := extension.OutboundQuality{
		Tag:        tag,
		Generation: v.generation,
		Version:    v.version,
		Updated:    v.updated,
		Reason:     v.reason,
		State:      extension.QualityUnknown,
	}
	q.Probe = snapshotProbeLocked(v, now)
	snapshotBucketsLocked(v, epoch, &q)
	q.State = resolveOutboundQualityState(v, q, now)
	if q.State == extension.QualityAvailable && q.Probe.Failures == 0 && q.Connect.Failures == 0 && q.FailedConnections == 0 {
		q.Reason = ""
		v.reason = ""
	}
	cacheUntil = updateOutboundCacheDeadline(v, q, now, cacheUntil)
	return q, cacheUntil
}

func snapshotProbeLocked(v *outboundQualityState, now time.Time) extension.QualityLatency {
	var probes qualityMoments
	var recentProbes []qualityProbeSample
	probeEpochs := make(map[int64]struct{})
	for _, p := range v.probes {
		if !p.at.IsZero() && now.Sub(p.at) <= v.probeTTL {
			probes.add(p.at, p.duration, p.failed)
			recentProbes = append(recentProbes, p)
			probeEpochs[qualityEpoch(p.at)] = struct{}{}
		}
	}
	probe := probes.snapshot(v.probeTTL)
	sort.Slice(recentProbes, func(i, j int) bool { return recentProbes[i].at.After(recentProbes[j].at) })
	var recentMoments qualityMoments
	for _, p := range recentProbes[:min(3, len(recentProbes))] {
		recentMoments.add(p.at, p.duration, p.failed)
	}
	recent := recentMoments.snapshot(0)
	probe.RecentMean, probe.RecentDeviation = recent.Mean, recent.Deviation
	probe.Buckets = len(probeEpochs)
	for _, p := range v.probes {
		if !p.at.IsZero() && qualityEpoch(p.at) == qualityEpoch(probe.Updated) {
			probe.RecentSamples++
			if p.failed {
				probe.RecentFailures++
			}
		}
	}
	return probe
}

func snapshotBucketsLocked(v *outboundQualityState, epoch int64, q *extension.OutboundQuality) {
	var rtt, connect, baselineRTT, baselineConnect qualityMoments
	latestLossEpoch := int64(-1)
	for _, b := range v.buckets {
		age := epoch - b.epoch
		if !b.used || age < 0 || age >= qualityHistoryBuckets {
			continue
		}
		if age >= qualityRecentBuckets {
			if b.lost == 0 && !b.corrected && b.connect.failures == 0 && b.failed == 0 {
				baselineRTT.merge(b.rtt)
				baselineConnect.merge(b.connect)
			}
			continue
		}
		rtt.merge(b.rtt)
		connect.merge(b.connect)
		if b.rtt.samples > 0 {
			q.RTT.Buckets++
		}
		if b.connect.samples > 0 {
			q.Connect.Buckets++
		}
		q.ClosedConnections += b.closed
		q.FailedConnections += b.failed
		if b.connectionFailureUpdated.After(q.ConnectionFailureUpdated) {
			q.ConnectionFailureUpdated = b.connectionFailureUpdated
		}
		q.Loss.Sent += b.sent
		q.Loss.Lost += b.lost
		q.Loss.Corrected = q.Loss.Corrected || b.corrected
		if b.sent > 0 {
			q.Loss.Buckets++
		}
		if (b.sent > 0 || b.lost > 0) && b.epoch > latestLossEpoch {
			latestLossEpoch = b.epoch
			q.Loss.RecentSent, q.Loss.RecentLost = max(b.sent, 1), b.lost
			if b.sent == 0 && b.lost == 0 {
				q.Loss.RecentSent = 0
			}
		}
		if b.lossUpdated.After(q.Loss.Updated) {
			q.Loss.Updated = b.lossUpdated
		}
	}
	if q.Loss.Lost > q.Loss.Sent {
		q.Loss.Lost = q.Loss.Sent
	}
	applyBucketLatencySnapshots(v, rtt, connect, baselineRTT, baselineConnect, q)
}

func applyBucketLatencySnapshots(v *outboundQualityState, rtt, connect, baselineRTT, baselineConnect qualityMoments, q *extension.OutboundQuality) {
	rttBuckets, connectBuckets := q.RTT.Buckets, q.Connect.Buckets
	q.RTT = rtt.snapshot(qualityRecentBuckets * extension.QualityInterval)
	q.RTT.Buckets = rttBuckets
	q.Connect = connect.snapshot(qualityRecentBuckets * extension.QualityInterval)
	q.Connect.Buckets = connectBuckets
	for _, b := range v.buckets {
		if !b.used {
			continue
		}
		if b.epoch == qualityEpoch(q.RTT.Updated) {
			recent := b.rtt.snapshot(0)
			q.RTT.RecentSamples = b.rtt.samples
			q.RTT.Latest = recent.Mean
			q.RTT.RecentMean, q.RTT.RecentDeviation = recent.Mean, recent.Deviation
		}
		if b.epoch == qualityEpoch(q.Connect.Updated) {
			q.Connect.RecentSamples, q.Connect.RecentFailures = b.connect.samples, b.connect.failures
			if b.connect.samples > b.connect.failures {
				recent := b.connect.snapshot(0)
				q.Connect.Latest = recent.Mean
				q.Connect.RecentMean, q.Connect.RecentDeviation = recent.Mean, recent.Deviation
			}
		}
	}
	rttBase, connectBase := baselineRTT.snapshot(0), baselineConnect.snapshot(0)
	q.RTT.Baseline, q.RTT.BaselineDeviation = rttBase.Mean, rttBase.Deviation
	q.Connect.Baseline, q.Connect.BaselineDeviation = connectBase.Mean, connectBase.Deviation
}

func resolveOutboundQualityState(v *outboundQualityState, q extension.OutboundQuality, now time.Time) extension.OutboundQualityState {
	if v.probeHealth.down || v.connectHealth.down || v.transportHealth.down {
		if v.probeHealth.down && v.probeHealth.recovery == 0 ||
			v.connectHealth.down && v.connectHealth.recovery == 0 ||
			v.transportHealth.down && v.transportHealth.recovery == 0 {
			return extension.QualityUnavailable
		}
		return extension.QualityRecovering
	}
	if q.Probe.Samples > q.Probe.Failures && now.Before(q.Probe.FreshUntil) {
		if v.probeHealth.failures > 0 ||
			v.connectHealth.failures > 0 && now.Sub(v.connectHealth.firstFailure) <= qualityConnectFailureWindow ||
			v.transportHealth.failures > 0 && now.Sub(v.transportHealth.firstFailure) <= qualityTransportFailureWindow {
			return extension.QualitySuspect
		}
		return extension.QualityAvailable
	}
	return extension.QualityUnknown
}

func updateOutboundCacheDeadline(v *outboundQualityState, q extension.OutboundQuality, now, cacheUntil time.Time) time.Time {
	cacheUntil = qualityCacheDeadline(now, cacheUntil, q.Probe.FreshUntil)
	cacheUntil = qualityCacheDeadline(now, cacheUntil, q.RTT.FreshUntil)
	cacheUntil = qualityCacheDeadline(now, cacheUntil, q.Connect.FreshUntil)
	if !q.Loss.Updated.IsZero() {
		cacheUntil = qualityCacheDeadline(now, cacheUntil, q.Loss.Updated.Add(time.Minute))
	}
	if !q.ConnectionFailureUpdated.IsZero() {
		cacheUntil = qualityCacheDeadline(now, cacheUntil, q.ConnectionFailureUpdated.Add(time.Minute))
	}
	if !v.connectHealth.firstFailure.IsZero() {
		cacheUntil = qualityCacheDeadline(now, cacheUntil, v.connectHealth.firstFailure.Add(qualityConnectFailureWindow))
	}
	if !v.transportHealth.firstFailure.IsZero() {
		cacheUntil = qualityCacheDeadline(now, cacheUntil, v.transportHealth.firstFailure.Add(qualityTransportFailureWindow))
	}
	return cacheUntil
}
