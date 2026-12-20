package observatory

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/xtls/xray-core/app/observatory/extension"
	"github.com/xtls/xray-core/app/outbound"
	"github.com/xtls/xray-core/app/routing"
	"github.com/xtls/xray-core/common/errors"
	v2net "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/session"
	"github.com/xtls/xray-core/common/utils"
	"github.com/xtls/xray-core/transport/internet/tagged"
	"google.golang.org/protobuf/proto"
)

type Observer struct {
	config *Config
	ctx    context.Context
	cancel context.CancelFunc

	statusLock sync.Mutex
	status     []*OutboundStatus
	timestamps map[string]int64
	overlay    *runtimeFeedbackOverlay
	monitored  map[string]struct{}
	quality    *QualityStore

	ohm        outbound.Manager
	dispatcher routing.Dispatcher
}

func (o *Observer) GetObservation(ctx context.Context) (proto.Message, error) {
	o.statusLock.Lock()
	defer o.statusLock.Unlock()
	return &ObservationResult{Status: o.snapshotObservationStatusLocked()}, nil
}

func (o *Observer) ReportOutboundSignal(signal *extension.OutboundSignal) {
	if signal == nil || signal.OutboundTag == "" || !o.acceptsRuntimeFeedback(signal.OutboundTag) {
		return
	}
	o.statusLock.Lock()
	if !o.monitoredTagLocked(signal.OutboundTag) {
		o.statusLock.Unlock()
		return
	}
	base := o.statusForTagLocked(signal.OutboundTag)
	o.overlay.applyWithStatus(signal, base, outboundStatusTimestamp(base, o.timestamps))
	o.statusLock.Unlock()
	if o.quality != nil {
		o.quality.RecordSignal(signal)
	}
}

func (o *Observer) EnableOutboundQuality() {
	if o.quality != nil {
		o.quality.Enable()
	}
}

func (o *Observer) NewOutboundQualityReporter(tag string) extension.OutboundQualityReporter {
	if o.quality == nil {
		return nil
	}
	return o.quality.Reporter(tag)
}

func (o *Observer) GetOutboundQuality() extension.OutboundQualitySnapshot {
	if o.quality == nil {
		return extension.OutboundQualitySnapshot{}
	}
	return o.quality.Snapshot()
}

func (o *Observer) Start() error {
	if o.quality != nil {
		o.quality.Start()
	}
	if o.config != nil && len(o.config.SubjectSelector) != 0 {
		go o.background()
	}
	return nil
}

func (o *Observer) Close() error {
	if o.quality != nil {
		o.quality.Close()
	}
	o.cancel()
	return nil
}

func (o *Observer) sleep(d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-o.ctx.Done():
		return false
	}
}

func (o *Observer) background() {
	for o.ctx.Err() == nil {
		outbounds := o.ohm.Select(o.config.SubjectSelector)

		o.clearRemovedOutbounds(outbounds)

		sleepTime := time.Second * 10
		if o.config.ProbeInterval != 0 {
			sleepTime = time.Duration(o.config.ProbeInterval)
		}

		if len(outbounds) == 0 {
			errors.LogWarning(o.ctx, "no outbound matches subjectSelector ", o.config.SubjectSelector)
			if !o.sleep(sleepTime) {
				return
			}
			continue
		}

		if !o.config.EnableConcurrency {
			sort.Strings(outbounds)
			for _, v := range outbounds {
				result := o.probe(v)
				o.updateStatusForResult(v, &result)
				if !o.sleep(sleepTime) {
					return
				}
			}
			continue
		}

		ch := make(chan struct{}, len(outbounds))

		for _, v := range outbounds {
			go func(v string) {
				result := o.probe(v)
				o.updateStatusForResult(v, &result)
				ch <- struct{}{}
			}(v)
		}

		for range outbounds {
			select {
			case <-ch:
			case <-o.ctx.Done():
				return
			}
		}
		if !o.sleep(sleepTime) {
			return
		}
	}
}

func (o *Observer) clearRemovedOutbounds(outbounds []string) {
	if o.quality != nil {
		o.quality.Prune(outbounds)
	}
	o.statusLock.Lock()
	defer o.statusLock.Unlock()
	o.setMonitoredTagsLocked(outbounds)
	if len(o.status) == 0 && len(o.overlay.statusByTag) == 0 {
		return
	}
	var pruned []*OutboundStatus
	for _, status := range o.status {
		if slices.Contains(outbounds, status.OutboundTag) {
			pruned = append(pruned, status)
		}
	}
	o.status = pruned
	for tag := range o.timestamps {
		if !slices.Contains(outbounds, tag) {
			delete(o.timestamps, tag)
		}
	}
	o.overlay.prune(outbounds)
}

// acceptsRuntimeFeedback 只接收当前 subject selector 命中的 tag，避免未监控出站污染观测结果。
func (o *Observer) acceptsRuntimeFeedback(tag string) bool {
	outbounds, ok := o.currentObservedOutbounds()
	if !ok {
		return false
	}
	o.statusLock.Lock()
	defer o.statusLock.Unlock()
	o.setMonitoredTagsLocked(outbounds)
	return o.monitoredTagLocked(tag)
}

func (o *Observer) currentObservedOutbounds() ([]string, bool) {
	if o.config == nil || len(o.config.SubjectSelector) == 0 {
		return nil, false
	}
	return o.ohm.Select(o.config.SubjectSelector), true
}

func (o *Observer) setMonitoredTagsLocked(outbounds []string) {
	o.monitored = make(map[string]struct{}, len(outbounds))
	for _, tag := range outbounds {
		o.monitored[tag] = struct{}{}
	}
}

func (o *Observer) monitoredTagLocked(tag string) bool {
	_, ok := o.monitored[tag]
	return ok
}

func (o *Observer) probeQualityTTL() time.Duration {
	interval := time.Duration(o.config.ProbeInterval)
	if interval <= 0 {
		interval = 10 * time.Second
	}
	period := interval + 5*time.Second
	if !o.config.EnableConcurrency {
		if tags, ok := o.currentObservedOutbounds(); ok {
			period *= time.Duration(max(1, len(tags)))
		}
	}
	return 2 * period
}

func (o *Observer) probe(outbound string) ProbeResult {
	errorCollectorForRequest := newErrorCollector()
	probeCtx, cancel := context.WithTimeout(o.ctx, time.Second*5)
	defer cancel()
	probeCtx = extension.WithProbeContext(probeCtx)
	var qualityProbe QualityProbe
	if o.quality != nil {
		qualityProbe = o.quality.BeginProbe(outbound, o.probeQualityTTL())
		if qualityProbe.FreshConnection {
			probeCtx = extension.FreshQualityProbe(probeCtx)
		}
	}

	httpTransport := http.Transport{
		DisableKeepAlives: true,
		Proxy: func(*http.Request) (*url.URL, error) {
			return nil, nil
		},
		DialContext: func(ctx context.Context, network string, addr string) (net.Conn, error) {
			dest, err := v2net.ParseDestination(network + ":" + addr)
			if err != nil {
				return nil, errors.New("cannot understand address").Base(err)
			}
			trackedCtx := session.TrackedConnectionError(ctx, errorCollectorForRequest)
			conn, err := tagged.Dialer(trackedCtx, o.dispatcher, dest, outbound)
			if err != nil {
				return nil, errors.New("cannot dial remote address ", dest).Base(err)
			}
			return conn, nil
		},
		TLSHandshakeTimeout: time.Second * 5,
	}
	defer httpTransport.CloseIdleConnections()
	httpClient := &http.Client{
		Transport: &httpTransport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Jar:     nil,
		Timeout: time.Second * 5,
	}
	probeURL := "https://www.google.com/generate_204"
	if o.config.ProbeUrl != "" {
		probeURL = o.config.ProbeUrl
	}
	trackedCtx := session.TrackedConnectionError(probeCtx, errorCollectorForRequest)
	startTime := time.Now()
	req, err := http.NewRequestWithContext(trackedCtx, http.MethodGet, probeURL, nil)
	var responseStatus int
	if err == nil {
		utils.TryDefaultHeadersWith(req.Header, "nav")
		var response *http.Response
		response, err = httpClient.Do(req)
		if err != nil {
			err = errors.New("outbound failed to relay connection").Base(err)
		} else {
			responseStatus = response.StatusCode
			if response.Body != nil {
				response.Body.Close()
			}
		}
	}
	GETTime := time.Since(startTime)
	if o.quality != nil {
		failed, reason := err != nil, ""
		if err != nil {
			reason = err.Error()
		} else if responseStatus < 200 || responseStatus >= 300 {
			failed, reason = true, fmt.Sprintf("healthcheck returned HTTP %d", responseStatus)
		}
		o.quality.RecordProbe(qualityProbe, GETTime, failed, reason)
	}
	if err != nil {
		errorMessage := "the outbound " + outbound + " is dead: GET request failed:" + err.Error() + "with outbound handler report underlying connection failed"
		errors.LogInfoInner(o.ctx, errorCollectorForRequest.UnderlyingError(), errorMessage)
		return ProbeResult{Alive: false, LastErrorReason: errorMessage}
	}
	errors.LogInfo(o.ctx, "the outbound ", outbound, " is alive:", GETTime.Seconds())
	return ProbeResult{Alive: true, Delay: GETTime.Milliseconds()}
}

func (o *Observer) updateStatusForResult(outbound string, result *ProbeResult) {
	o.statusLock.Lock()
	defer o.statusLock.Unlock()
	var status *OutboundStatus
	if location := o.findStatusLocationLockHolderOnly(outbound); location != -1 {
		status = o.status[location]
	} else {
		status = &OutboundStatus{}
		o.status = append(o.status, status)
	}

	now := time.Now()
	status.LastTryTime = now.Unix()
	if o.timestamps == nil {
		o.timestamps = make(map[string]int64)
	}
	o.timestamps[outbound] = now.UnixNano()
	status.OutboundTag = outbound
	status.Alive = result.Alive
	if result.Alive {
		status.Delay = result.Delay
		status.LastSeenTime = status.LastTryTime
		status.LastErrorReason = ""
	} else {
		status.LastErrorReason = result.LastErrorReason
		status.Delay = deadDelayMs
	}
}

func (o *Observer) snapshotObservationStatusLocked() []*OutboundStatus {
	return o.overlay.merge(o.status, o.timestamps)
}

func (o *Observer) findStatusLocationLockHolderOnly(outbound string) int {
	for i, v := range o.status {
		if v.OutboundTag == outbound {
			return i
		}
	}
	return -1
}

func (o *Observer) statusForTagLocked(outbound string) *OutboundStatus {
	location := o.findStatusLocationLockHolderOnly(outbound)
	if location == -1 {
		return nil
	}
	return o.status[location]
}

func New(ctx context.Context, config *Config, outboundManager outbound.Manager, dispatcher routing.Dispatcher) *Observer {
	ctx, cancel := context.WithCancel(ctx)
	return &Observer{
		config:     config,
		ctx:        ctx,
		cancel:     cancel,
		ohm:        outboundManager,
		dispatcher: dispatcher,
		timestamps: make(map[string]int64),
		overlay:    newRuntimeFeedbackOverlay(),
		quality:    NewQualityStore(config.SubjectSelector),
	}
}
