package observatory

import (
	"testing"
	"time"

	"github.com/apernet/quic-go/http3"
	"github.com/xtls/xray-core/app/observatory/extension"
	"github.com/xtls/xray-core/app/outbound"
	"github.com/xtls/xray-core/common/errors"
)

type staticOutboundSelector struct {
	outbound.Manager
	selected []string
}

func (s *staticOutboundSelector) Select([]string) []string {
	return append([]string(nil), s.selected...)
}

func newMonitoredObserver() *Observer {
	return &Observer{
		config:  &Config{SubjectSelector: []string{"proxy-"}},
		ohm:     &staticOutboundSelector{selected: []string{"proxy-a"}},
		overlay: newRuntimeFeedbackOverlay(),
	}
}

func TestObserverUpdateStatusPrunesStaleOutbounds(t *testing.T) {
	observer := &Observer{
		status: []*OutboundStatus{
			{
				OutboundTag:     "keep",
				Alive:           true,
				Delay:           42,
				LastErrorReason: "",
				LastSeenTime:    111,
				LastTryTime:     222,
			},
			{
				OutboundTag:     "drop",
				Alive:           false,
				Delay:           deadDelayMs,
				LastErrorReason: "probe failed",
				LastSeenTime:    333,
				LastTryTime:     444,
			},
		},
		overlay: newRuntimeFeedbackOverlay(),
	}

	observer.clearRemovedOutbounds([]string{"keep"})

	if len(observer.status) != 1 {
		t.Fatalf("expected 1 status after pruning, got %d", len(observer.status))
	}

	got := observer.status[0]
	if got.OutboundTag != "keep" {
		t.Fatalf("expected remaining status for keep, got %q", got.OutboundTag)
	}
	if !got.Alive {
		t.Fatal("expected remaining status to preserve Alive field")
	}
	if got.Delay != 42 {
		t.Fatalf("expected remaining status to preserve Delay, got %d", got.Delay)
	}
	if got.LastSeenTime != 111 {
		t.Fatalf("expected remaining status to preserve LastSeenTime, got %d", got.LastSeenTime)
	}
	if got.LastTryTime != 222 {
		t.Fatalf("expected remaining status to preserve LastTryTime, got %d", got.LastTryTime)
	}
}

func TestObserverUpdateStatusClearsWhenNoOutboundsRemain(t *testing.T) {
	observer := &Observer{
		status:  []*OutboundStatus{{OutboundTag: "drop-1"}, {OutboundTag: "drop-2"}},
		overlay: newRuntimeFeedbackOverlay(),
	}
	observer.overlay.apply(&extension.OutboundSignal{OutboundTag: "drop-3", Kind: extension.OutboundSignalDialFailure, Reason: "boom"})

	observer.clearRemovedOutbounds(nil)

	if len(observer.status) != 0 {
		t.Fatalf("expected all statuses to be removed, got %d", len(observer.status))
	}
	if len(observer.overlay.statusByTag) != 0 {
		t.Fatalf("expected overlay statuses to be removed, got %d", len(observer.overlay.statusByTag))
	}
}

func TestObserverBusinessFailureOverridesProbeStatus(t *testing.T) {
	observer := newMonitoredObserver()
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "dial failed"})

	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 {
		t.Fatalf("expected 1 status, got %d", len(result))
	}
	if result[0].Alive {
		t.Fatal("expected business failure to mark outbound dead")
	}
	if result[0].Delay != deadDelayMs {
		t.Fatalf("expected dead delay, got %d", result[0].Delay)
	}
	if result[0].LastErrorReason != "dial failed" {
		t.Fatalf("expected failure reason to be preserved, got %q", result[0].LastErrorReason)
	}
}

func TestObserverBusinessFailureIgnoresUnmonitoredTag(t *testing.T) {
	observer := &Observer{
		config:    &Config{SubjectSelector: []string{"proxy-"}},
		ohm:       &staticOutboundSelector{selected: []string{"proxy-a"}},
		overlay:   newRuntimeFeedbackOverlay(),
		monitored: nil,
	}

	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "direct", Kind: extension.OutboundSignalDialFailure, Reason: "dial failed"})

	if result := observer.snapshotObservationStatusLocked(); len(result) != 0 {
		t.Fatalf("expected unmonitored tag to be ignored, got %d statuses", len(result))
	}
}

func TestObserverBusinessFailureAcceptsMonitoredTagBeforeFirstProbe(t *testing.T) {
	observer := &Observer{
		config:  &Config{SubjectSelector: []string{"proxy-"}},
		ohm:     &staticOutboundSelector{selected: []string{"proxy-a"}},
		overlay: newRuntimeFeedbackOverlay(),
	}

	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "dial failed"})

	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 {
		t.Fatalf("expected monitored tag to be accepted before first probe, got %d statuses", len(result))
	}
	if result[0].OutboundTag != "proxy-a" || result[0].Alive {
		t.Fatalf("expected monitored tag synthetic dead status, got %+v", result[0])
	}
}

func TestObserverAcceptsRuntimeFeedbackRefreshesSelectorChanges(t *testing.T) {
	selector := &staticOutboundSelector{selected: []string{"proxy-a"}}
	observer := &Observer{
		config:  &Config{SubjectSelector: []string{"proxy-"}},
		ohm:     selector,
		overlay: newRuntimeFeedbackOverlay(),
	}

	if !observer.acceptsRuntimeFeedback("proxy-a") {
		t.Fatal("expected initial monitored tag to be accepted")
	}

	selector.selected = []string{"proxy-b"}
	if !observer.acceptsRuntimeFeedback("proxy-b") {
		t.Fatal("expected newly monitored tag to be accepted after selector change")
	}
	if observer.acceptsRuntimeFeedback("proxy-a") {
		t.Fatal("expected removed tag to be ignored after selector change")
	}
}

func TestObserverBusinessSuccessRestoresSyntheticAliveStatus(t *testing.T) {
	observer := newMonitoredObserver()
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalRelaySuccess})

	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 {
		t.Fatalf("expected synthetic status, got %d entries", len(result))
	}
	if !result[0].Alive {
		t.Fatal("expected relay success to synthesize alive status")
	}
	if result[0].Delay <= 0 {
		t.Fatalf("expected positive synthetic delay, got %d", result[0].Delay)
	}
}

func TestObserverBusinessFailureNeedsSecondStrikeAfterWarmup(t *testing.T) {
	observer := newMonitoredObserver()
	observer.status = []*OutboundStatus{{OutboundTag: "proxy-a", Alive: true, Delay: 20, LastSeenTime: 10, LastTryTime: 10}}
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "dial failed"})

	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 {
		t.Fatalf("expected 1 status, got %d", len(result))
	}
	if !result[0].Alive {
		t.Fatal("expected first failure after warmup to keep outbound alive")
	}
}

func TestObserverBusinessSuccessNeedsRecoveryStreakAfterDown(t *testing.T) {
	observer := newMonitoredObserver()
	observer.status = []*OutboundStatus{{OutboundTag: "proxy-a", Alive: true, Delay: 20, LastSeenTime: 10, LastTryTime: 10}}
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "dial failed"})
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "dial failed"})

	for i := 0; i < 5; i++ {
		observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalRelaySuccess})
		result := observer.snapshotObservationStatusLocked()
		if result[0].Alive {
			t.Fatalf("expected recovery streak to continue building before restore, round=%d", i)
		}
	}

	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalRelaySuccess})
	result := observer.snapshotObservationStatusLocked()
	if result[0].Alive {
		t.Fatal("expected sixth success to keep outbound down")
	}

	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalRelaySuccess})
	result = observer.snapshotObservationStatusLocked()
	if !result[0].Alive {
		t.Fatal("expected seventh success to restore outbound alive")
	}
}

func TestObserverNewProbeClearsOldFailureStreak(t *testing.T) {
	observer := newMonitoredObserver()
	observer.status = []*OutboundStatus{{OutboundTag: "proxy-a", Alive: true, Delay: 20, LastSeenTime: 10, LastTryTime: 10}}

	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "dial failed 1"})
	observer.status[0].LastTryTime = time.Now().Unix() + 2
	observer.status[0].LastSeenTime = observer.status[0].LastTryTime
	result := observer.snapshotObservationStatusLocked()
	if !result[0].Alive {
		t.Fatal("expected newer probe result to keep outbound alive")
	}

	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "dial failed 2"})
	result = observer.snapshotObservationStatusLocked()
	if !result[0].Alive {
		t.Fatal("expected fresh failure streak to restart after newer probe")
	}
}

func TestObserverBusinessFailureIgnoresGracefulH3Close(t *testing.T) {
	observer := newMonitoredObserver()
	observer.status = []*OutboundStatus{{OutboundTag: "proxy-a", Alive: true, Delay: 20, LastSeenTime: 10, LastTryTime: 10}}
	cause := errors.New("proxy/vless/outbound: failed to transfer request payload").Base(&http3.Error{ErrorCode: http3.ErrCodeNoError})
	for i := 0; i < runtimeFeedbackDownThreshold; i++ {
		observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalPreRelayProxyFailure, Reason: cause.Error(), Cause: cause})
	}
	if state := observer.overlay.statusByTag["proxy-a"]; state != nil {
		t.Fatalf("expected graceful h3 close to leave no overlay state, got %+v", state)
	}
	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 || !result[0].Alive {
		t.Fatalf("expected graceful h3 close to keep outbound alive, got %+v", result)
	}
}

func TestObserverBusinessFailureCountsH3FrameError(t *testing.T) {
	observer := newMonitoredObserver()
	observer.status = []*OutboundStatus{{OutboundTag: "proxy-a", Alive: true, Delay: 20, LastSeenTime: 10, LastTryTime: 10}}
	cause := errors.New("proxy/vless/outbound: failed to transfer request payload").Base(&http3.Error{Remote: true, ErrorCode: http3.ErrCodeFrameUnexpected})
	for i := 0; i < runtimeFeedbackDownThreshold; i++ {
		observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalPreRelayProxyFailure, Reason: cause.Error(), Cause: cause})
	}
	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 || result[0].Alive {
		t.Fatalf("expected real h3 error to mark outbound dead, got %+v", result)
	}
}

func TestObserverDialSuccessDoesNotResetFailureStreakOrResurrect(t *testing.T) {
	observer := newMonitoredObserver()
	observer.updateStatusForResult("proxy-a", &ProbeResult{Alive: true, Delay: 20})

	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalPreRelayProxyFailure, Reason: "fail-1"})
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialSuccess})
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialSuccess})
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalPreRelayProxyFailure, Reason: "fail-2"})

	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 || result[0].Alive {
		t.Fatalf("expected dial success not to clear failure streak, got %+v", result)
	}

	for i := 0; i < runtimeFeedbackRecoverThreshold+2; i++ {
		observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialSuccess})
	}
	result = observer.snapshotObservationStatusLocked()
	if len(result) != 1 || result[0].Alive {
		t.Fatalf("expected dial success not to resurrect dead outbound, got %+v", result)
	}
}

func TestObserverNewProbeBetweenFailuresResetsStreakWithoutRead(t *testing.T) {
	observer := newMonitoredObserver()
	observer.updateStatusForResult("proxy-a", &ProbeResult{Alive: true, Delay: 20})

	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "fail-1"})
	time.Sleep(2 * time.Millisecond)
	observer.updateStatusForResult("proxy-a", &ProbeResult{Alive: true, Delay: 22})
	time.Sleep(2 * time.Millisecond)
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "fail-2"})

	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 || !result[0].Alive {
		t.Fatalf("expected intervening probe to reset failure streak without intermediate read, got %+v", result)
	}
}

func TestObserverSameSecondProbeOverridesEarlierBusinessFailure(t *testing.T) {
	observer := newMonitoredObserver()
	observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalDialFailure, Reason: "fail"})
	time.Sleep(2 * time.Millisecond)
	observer.updateStatusForResult("proxy-a", &ProbeResult{Alive: true, Delay: 25})

	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 || !result[0].Alive {
		t.Fatalf("expected newer nanosecond probe in same wall second to override earlier business failure, got %+v", result)
	}
}

func TestObserverRecoveryFromDeadDelayUsesSyntheticDelay(t *testing.T) {
	observer := newMonitoredObserver()
	observer.updateStatusForResult("proxy-a", &ProbeResult{Alive: false, LastErrorReason: "timeout"})
	time.Sleep(2 * time.Millisecond)
	for i := 0; i < runtimeFeedbackRecoverThreshold; i++ {
		observer.ReportOutboundSignal(&extension.OutboundSignal{OutboundTag: "proxy-a", Kind: extension.OutboundSignalRelaySuccess})
	}
	result := observer.snapshotObservationStatusLocked()
	if len(result) != 1 || !result[0].Alive {
		t.Fatalf("expected outbound to recover after relay successes, got %+v", result)
	}
	if result[0].Delay != defaultSyntheticAliveDelayMs {
		t.Fatalf("expected recovered delay=%d, got %d", defaultSyntheticAliveDelayMs, result[0].Delay)
	}
}
