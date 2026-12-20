package http

import (
	"context"
	"errors"
	"io"
	stdhttp "net/http"
	"testing"

	"github.com/xtls/xray-core/app/observatory/extension"
	"github.com/xtls/xray-core/common/buf"
	v2net "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/session"
)

type captureSignalTracker struct {
	signals []*extension.OutboundSignal
}

func (c *captureSignalTracker) SubmitOutboundSignal(signal *extension.OutboundSignal) {
	copied := *signal
	c.signals = append(c.signals, &copied)
}

func newTrackedHTTPOutboundContext(dest v2net.Destination) (context.Context, *captureSignalTracker) {
	tracker := &captureSignalTracker{}
	ctx := session.ContextWithOutbounds(context.Background(), []*session.Outbound{{
		Tag:    "out_hb_https",
		Target: dest,
	}})
	ctx = session.TrackedOutboundSignal(ctx, tracker)
	return ctx, tracker
}

func TestHTTPConnectTargetRejectionsDoNotReportOutboundFailure(t *testing.T) {
	nonLinkCodes := []int{
		stdhttp.StatusBadRequest,
		stdhttp.StatusForbidden,
		stdhttp.StatusNotFound,
		stdhttp.StatusMethodNotAllowed,
		stdhttp.StatusConflict,
		stdhttp.StatusGone,
		stdhttp.StatusUnavailableForLegalReasons,
		stdhttp.StatusBadGateway,
		stdhttp.StatusGatewayTimeout,
	}
	for _, code := range nonLinkCodes {
		ctx, tracker := newTrackedHTTPOutboundContext(v2net.TCPDestination(v2net.DomainAddress("mtalk.google.com"), 5228))
		err := httpConnectStatusError(&stdhttp.Response{StatusCode: code, Status: stdhttp.StatusText(code)})
		if !session.IsNonLinkOutboundFailure(err) {
			t.Fatalf("status %d should be classified as non-link failure", code)
		}
		session.SubmitOutboundPreRelayProxyFailureToOriginator(ctx, err)
		if len(tracker.signals) != 0 {
			t.Fatalf("status %d emitted unexpected outbound signal: %+v", code, tracker.signals)
		}
	}
}

func TestHTTPConnectProxyErrorsStillReportOutboundFailure(t *testing.T) {
	proxyErrorCodes := []int{
		stdhttp.StatusUnauthorized,
		stdhttp.StatusProxyAuthRequired,
		stdhttp.StatusTooManyRequests,
		stdhttp.StatusInternalServerError,
		stdhttp.StatusServiceUnavailable,
	}
	for _, code := range proxyErrorCodes {
		ctx, tracker := newTrackedHTTPOutboundContext(v2net.TCPDestination(v2net.DomainAddress("example.com"), 443))
		err := httpConnectStatusError(&stdhttp.Response{StatusCode: code, Status: stdhttp.StatusText(code)})
		if session.IsNonLinkOutboundFailure(err) {
			t.Fatalf("status %d should remain a proxy link failure", code)
		}
		session.SubmitOutboundPreRelayProxyFailureToOriginator(ctx, err)
		if len(tracker.signals) != 1 || tracker.signals[0].Kind != extension.OutboundSignalPreRelayProxyFailure {
			t.Fatalf("status %d did not report pre-relay proxy failure: %+v", code, tracker.signals)
		}
	}

	ctx, tracker := newTrackedHTTPOutboundContext(v2net.TCPDestination(v2net.DomainAddress("example.com"), 443))
	session.SubmitOutboundPreRelayProxyFailureToOriginator(ctx, errors.Join(io.ErrUnexpectedEOF))
	if len(tracker.signals) != 1 || tracker.signals[0].Kind != extension.OutboundSignalPreRelayProxyFailure {
		t.Fatalf("unexpected TCP disconnect signal: %+v", tracker.signals)
	}
}

func TestHTTPOutboundUDPRejectionIsNonLinkFailure(t *testing.T) {
	client := &Client{}
	ctx, tracker := newTrackedHTTPOutboundContext(v2net.UDPDestination(v2net.DomainAddress("example.com"), 443))
	err := client.Process(ctx, &buf.Link{})
	if err == nil {
		t.Fatal("expected UDP rejection error")
	}
	if !session.IsNonLinkOutboundFailure(err) {
		t.Fatalf("expected UDP rejection to be marked non-link failure, got %v", err)
	}
	session.SubmitOutboundPreRelayProxyFailureToOriginator(ctx, err)
	if len(tracker.signals) != 0 {
		t.Fatalf("expected UDP rejection not to report outbound failure, got %+v", tracker.signals)
	}
}
