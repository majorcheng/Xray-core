package splithttp

import (
	"context"
	gotls "crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/apernet/quic-go"
	"github.com/apernet/quic-go/http3"
	"github.com/xtls/xray-core/app/observatory/extension"
	"github.com/xtls/xray-core/common/http2"
	v2net "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/protocol/tls/cert"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/common/signal/done"
	testtcp "github.com/xtls/xray-core/testing/servers/tcp"
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/finalmask/noise"
	"github.com/xtls/xray-core/transport/internet/stat"
	"github.com/xtls/xray-core/transport/internet/tls"
)

func TestQUICQualityTimeout(t *testing.T) {
	if !quicQualityFailure(&quic.HandshakeTimeoutError{}) {
		t.Fatal("QUIC handshake timeout was classified as normal close")
	}
}

func TestQUICQualityCloseClassification(t *testing.T) {
	for _, tc := range []struct {
		err    error
		failed bool
	}{
		{nil, false},
		{context.Canceled, false},
		{context.DeadlineExceeded, false},
		{net.ErrClosed, false},
		{&quic.ApplicationError{ErrorCode: 0}, false},
		{&quic.ApplicationError{ErrorCode: 0x100}, false},
		{&quic.ApplicationError{ErrorCode: 0x101}, true},
		{&quic.TransportError{ErrorCode: quic.NoError}, false},
		{&quic.TransportError{ErrorCode: quic.ConnectionRefused}, true},
		{&quic.StatelessResetError{}, true},
		{&quic.IdleTimeoutError{}, true},
		{fmt.Errorf("wrapped: %w", &quic.HandshakeTimeoutError{}), true},
	} {
		if got := quicQualityFailure(tc.err); got != tc.failed {
			t.Errorf("%v failed=%v want %v", tc.err, got, tc.failed)
		}
	}
}

type quicQualityEvents chan extension.TransportQualityEvent

func (quicQualityEvents) Enabled() bool                                           { return true }
func (quicQualityEvents) Close()                                                  {}
func (e quicQualityEvents) ReportTransport(event extension.TransportQualityEvent) { e <- event }

func TestQUICQualityH3Lifecycle(t *testing.T) {
	t.Run("direct", func(t *testing.T) {
		testQUICQualityH3Lifecycle(t, nil)
	})
	t.Run("finalmask", func(t *testing.T) {
		testQUICQualityH3Lifecycle(t, []*serial.TypedMessage{serial.ToTypedMessage(&noise.Config{})})
	})
}

func testQUICQualityH3Lifecycle(t *testing.T, masks []*serial.TypedMessage) {
	t.Helper()
	// 真实 loopback H3 握手/HTTP 往返；不验证广域网丢包或 server 发送端统计。
	certificate, hash := cert.MustGenerate(nil, cert.CommonName("localhost"))
	certPEM, keyPEM := certificate.ToPEM()
	pair, err := gotls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := quic.ListenAddrEarly("127.0.0.1:0", &gotls.Config{Certificates: []gotls.Certificate{pair}, NextProtos: []string{"h3"}}, &quic.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	server := &http3.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })}
	served := make(chan error, 1)
	go func() { served <- server.ServeListener(listener) }()
	t.Cleanup(func() { server.Close(); <-served })
	events := make(quicQualityEvents, 16)
	tlsSettings := serial.ToTypedMessage(&tls.Config{NextProtocol: []string{"h3"}, ServerName: "localhost", PinnedPeerCertSha256: [][]byte{hash[:]}})
	settings, err := internet.ToMemoryStreamConfig(&internet.StreamConfig{
		ProtocolName: "splithttp",
		TransportSettings: []*internet.TransportConfig{{
			ProtocolName: "splithttp", Settings: serial.ToTypedMessage(&Config{Path: "/health"}),
		}},
		SecurityType:     tlsSettings.Type,
		SecuritySettings: []*serial.TypedMessage{tlsSettings},
		QuicParams:       &internet.QuicParams{DisableChromeParrot: true, Congestion: "reno"},
		Udpmasks:         masks,
	})
	if err != nil {
		t.Fatal(err)
	}
	if settings.FinalMask.HasMasks() != (len(masks) != 0) {
		t.Fatal("FinalMask initialization does not match configured masks")
	}
	settings.OutboundQuality = events
	dest := v2net.UDPDestination(v2net.LocalHostIP, v2net.Port(listener.Addr().(*net.UDPAddr).Port))
	client := createHTTPClient(context.Background(), dest, settings, nil).(*DefaultDialerClient)
	t.Cleanup(func() { client.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://localhost/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	client.Close()
	var id uint64
	var started, attached, handshake int
	for {
		select {
		case e := <-events:
			if id == 0 {
				id = e.ID
			}
			if e.ID != id {
				t.Fatal("one physical connection reported multiple identities")
			}
			switch e.Kind {
			case extension.TransportQualityStarted:
				started++
			case extension.TransportQualityAttached:
				attached++
				if e.Peer == "" || e.Stats == nil {
					t.Fatal("connection ownership/stats absent")
				}
			case extension.TransportQualityHandshake:
				handshake++
				if e.Duration <= 0 {
					t.Fatal("missing handshake duration")
				}
			case extension.TransportQualityClosed:
				if started != 1 || attached != 1 || handshake != 1 || e.Failed || e.Sample == nil || e.Sample.PacketsSent == 0 || e.Sample.SmoothedRTT <= 0 {
					t.Fatalf("invalid H3 lifecycle: started=%d attached=%d handshake=%d final=%+v", started, attached, handshake, e)
				}
				return
			}
		case <-ctx.Done():
			t.Fatal("H3 quality lifecycle did not finish", ctx.Err())
		}
	}
}

func TestQUICQualityFreshProbeBypassesPool(t *testing.T) {
	settings := &internet.MemoryStreamConfig{ProtocolName: "splithttp", ProtocolSettings: &Config{}}
	dest := v2net.TCPDestination(v2net.LocalHostIP, 443)
	d := &dialer{ctx: context.Background(), settings: settings, xmux: make(map[dialerConf]*XmuxManager)}
	defer d.Close()
	regular, pool, err := d.getHTTPClient(context.Background(), dest, settings)
	if err != nil {
		t.Fatal(err)
	}
	fresh, privatePool, err := d.getHTTPClient(extension.FreshQualityProbe(context.Background()), dest, settings)
	if err != nil {
		t.Fatal(err)
	}
	if pool == nil || privatePool != nil || regular == fresh {
		t.Fatal("recovery probe reused ordinary pool")
	}
	regular.(*DefaultDialerClient).Close()
	fresh.(*DefaultDialerClient).Close()
}

func TestQUICQualityIdleTimeoutDependsOnKeepAlive(t *testing.T) {
	if quicQualityFailureWithKeepAlive(&quic.IdleTimeoutError{}, false) {
		t.Fatal("idle timeout without keepalive should not be classified as link failure")
	}
	if !quicQualityFailureWithKeepAlive(&quic.IdleTimeoutError{}, true) {
		t.Fatal("idle timeout with keepalive enabled should be classified as link failure")
	}
}

type failingReadConn struct {
	net.Conn
	readErr error
}

func (c *failingReadConn) Read([]byte) (int, error) { return 0, c.readErr }

func TestStreamQualityConnLifecycleAndErrors(t *testing.T) {
	t.Run("dial failure", func(t *testing.T) {
		events := make(quicQualityEvents, 8)
		dialErr := errors.New("connection refused")
		_, err := dialStreamWithQuality(context.Background(), events, func(context.Context) (net.Conn, error) {
			return nil, dialErr
		})
		if !errors.Is(err, dialErr) {
			t.Fatalf("unexpected dial error: %v", err)
		}
		e1, e2 := <-events, <-events
		if e1.Kind != extension.TransportQualityStarted || !e1.SkipConnectLatency {
			t.Fatalf("unexpected start event: %+v", e1)
		}
		if e2.Kind != extension.TransportQualityClosed || !e2.Failed {
			t.Fatalf("unexpected close event: %+v", e2)
		}
	})

	t.Run("normal eof close", func(t *testing.T) {
		events := make(quicQualityEvents, 8)
		c1, c2 := net.Pipe()
		defer c2.Close()
		conn, err := dialStreamWithQuality(context.Background(), events, func(context.Context) (net.Conn, error) {
			return &failingReadConn{Conn: c1, readErr: io.EOF}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = conn.Read(make([]byte, 8))
		_ = conn.Close()
		<-events // started
		<-events // handshake
		closed := <-events
		if closed.Kind != extension.TransportQualityClosed || closed.Failed {
			t.Fatalf("normal EOF close reported failure: %+v", closed)
		}
	})

	t.Run("abnormal read error", func(t *testing.T) {
		events := make(quicQualityEvents, 8)
		c1, c2 := net.Pipe()
		defer c2.Close()
		conn, err := dialStreamWithQuality(context.Background(), events, func(context.Context) (net.Conn, error) {
			return &failingReadConn{Conn: c1, readErr: errors.New("reset by peer")}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = conn.Read(make([]byte, 8))
		_ = conn.Close()
		<-events // started
		<-events // handshake
		closed := <-events
		if closed.Kind != extension.TransportQualityClosed || !closed.Failed {
			t.Fatalf("abnormal read error did not report failure: %+v", closed)
		}
	})

	t.Run("h2 lost ping reports failure", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			events, tr, serverRaw := startStreamQualityH2(t)
			doneReq := make(chan error, 1)
			go func() {
				req, _ := http.NewRequest("GET", "https://example.com/", nil)
				resp, err := tr.RoundTrip(req)
				if err != nil {
					doneReq <- err
					return
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				time.Sleep(15 * time.Second)
				req2, _ := http.NewRequest("GET", "https://example.com/2", nil)
				_, err = tr.RoundTrip(req2)
				doneReq <- err
			}()
			serveFirstH2Response(t, serverRaw)
			go io.Copy(io.Discard, serverRaw)
			if err := <-doneReq; err == nil {
				t.Fatal("expected second request to fail on lost ping")
			}
			closed := waitStreamQualityClosed(events)
			if !closed.Failed || !strings.Contains(closed.Reason, "client connection lost") {
				t.Fatalf("lost ping did not report failure: %+v", closed)
			}
		})
	})

	t.Run("h2 explicit close does not report failure", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			events, tr, serverRaw := startStreamQualityH2(t)
			doneReq := make(chan error, 1)
			go func() {
				req, _ := http.NewRequest("GET", "https://example.com/", nil)
				resp, err := tr.RoundTrip(req)
				if err != nil {
					doneReq <- err
					return
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				doneReq <- nil
			}()
			serveFirstH2Response(t, serverRaw)
			go io.Copy(io.Discard, serverRaw)
			if err := <-doneReq; err != nil {
				t.Fatalf("first request failed: %v", err)
			}
			tr.CloseIdleConnections()
			if closed := waitStreamQualityClosed(events); closed.Failed {
				t.Fatalf("explicit close reported failure: %+v", closed)
			}
		})
	})
}

func startStreamQualityH2(t *testing.T) (quicQualityEvents, *http2.Transport, net.Conn) {
	t.Helper()
	events := make(quicQualityEvents, 8)
	clientRaw, serverRaw := net.Pipe()
	t.Cleanup(func() { _ = serverRaw.Close() })
	conn, err := dialStreamWithQuality(context.Background(), events, func(context.Context) (net.Conn, error) {
		return clientRaw, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	tr := &http2.Transport{
		Browser: http2.Chromium,
		DialTLSContext: func(context.Context, string, string, *gotls.Config) (net.Conn, error) {
			return conn, nil
		},
	}
	return events, tr, serverRaw
}

func serveFirstH2Response(t *testing.T, serverRaw net.Conn) {
	t.Helper()
	if _, err := io.ReadFull(serverRaw, make([]byte, len(http2.ClientPreface))); err != nil {
		t.Fatal(err)
	}
	fr := http2.NewFramer(serverRaw, serverRaw)
	for range 3 { // SETTINGS, WINDOW_UPDATE, HEADERS
		if _, err := fr.ReadFrame(); err != nil {
			t.Fatal(err)
		}
	}
	_ = fr.WriteSettings()
	_, _ = fr.ReadFrame() // SETTINGS ACK
	_ = fr.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, BlockFragment: []byte{0x88}, EndHeaders: true, EndStream: true})
}

func waitStreamQualityClosed(events quicQualityEvents) extension.TransportQualityEvent {
	<-events // started
	<-events // handshake
	return <-events
}

func TestWaitReadCloserFailPropagatesRealError(t *testing.T) {
	wrc := &WaitReadCloser{wait: done.New()}
	sentinel := errors.New("upstream 502")
	go func() {
		time.Sleep(5 * time.Millisecond)
		wrc.Fail(sentinel)
	}()
	_, err := wrc.Read(make([]byte, 16))
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected real error %v, got %v", sentinel, err)
	}
}

func runStreamQualityALPNRoundTrip(t *testing.T, serverALPN []string, fingerprint string) {
	t.Helper()
	certificate, hash := cert.MustGenerate(nil, cert.CommonName("localhost"))
	port := testtcp.PickPort()
	serverCert := tls.ParseCertificate(certificate)
	serverCert.OneTimeLoading = true
	serverSettings := &internet.MemoryStreamConfig{
		ProtocolName:     "splithttp",
		ProtocolSettings: &Config{Path: "/alpn"},
		SecurityType:     "tls",
		SecuritySettings: &tls.Config{
			Certificate:  []*tls.Certificate{serverCert},
			NextProtocol: serverALPN,
		},
	}
	ln, err := ListenXH(t.Context(), v2net.LocalHostIP, port, serverSettings, func(_ context.Context, c stat.Connection) {
		go func() {
			defer c.Close()
			var b [64]byte
			_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
			n, err := c.Read(b[:])
			if err != nil {
				return
			}
			_, _ = c.Write(b[:n])
		}()
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	events := make(quicQualityEvents, 64)
	clientSettings := &internet.MemoryStreamConfig{
		ProtocolName:     "splithttp",
		ProtocolSettings: &Config{Path: "/alpn"},
		SecurityType:     "tls",
		SecuritySettings: &tls.Config{
			ServerName:           "localhost",
			PinnedPeerCertSha256: [][]byte{hash[:]},
			Fingerprint:          fingerprint,
		},
		OutboundQuality: events,
	}
	d, err := NewDialer(t.Context(), clientSettings)
	if err != nil {
		t.Fatal(err)
	}
	dest := v2net.TCPDestination(v2net.DomainAddress("localhost"), port)
	roundTrip := func(ctx context.Context, msg string) {
		conn, err := d.Dial(ctx, dest)
		if err != nil {
			t.Fatalf("dial %q failed: %v", msg, err)
		}
		if _, err := conn.Write([]byte(msg)); err != nil {
			_ = conn.Close()
			t.Fatalf("write %q failed: %v", msg, err)
		}
		buf := make([]byte, len(msg))
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := io.ReadFull(conn, buf); err != nil {
			_ = conn.Close()
			t.Fatalf("read %q failed: %v", msg, err)
		}
		if string(buf) != msg {
			_ = conn.Close()
			t.Fatalf("echo=%q want %q", string(buf), msg)
		}
		_ = conn.Close()
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	roundTrip(ctx, "regular-alpn")
	roundTrip(extension.FreshQualityProbe(ctx), "fresh-probe")
	_ = d.(*dialer).Close()

	assertStreamQualityLifecycle(t, ctx, events)
}

func assertStreamQualityLifecycle(t *testing.T, ctx context.Context, events <-chan extension.TransportQualityEvent) {
	t.Helper()
	type state struct{ started, handshake, closed bool }
	seen := make(map[uint64]*state)
	for {
		select {
		case e := <-events:
			st := seen[e.ID]
			if st == nil {
				st = &state{}
				seen[e.ID] = st
			}
			switch e.Kind {
			case extension.TransportQualityStarted:
				if !e.SkipConnectLatency {
					t.Fatalf("expected SkipConnectLatency for stream conn: %+v", e)
				}
				st.started = true
			case extension.TransportQualityHandshake:
				st.handshake = true
			case extension.TransportQualityClosed:
				if e.Failed {
					t.Fatalf("unexpected failed close event: %+v", e)
				}
				st.closed = true
				if st.started && st.handshake {
					return
				}
			}
		case <-ctx.Done():
			t.Fatalf("timed out waiting for ALPN stream quality lifecycle: seen=%+v", seen)
		}
	}
}

func TestStreamQualityConnALPNNegotiation(t *testing.T) {
	t.Run("h2/stdlib", func(t *testing.T) {
		runStreamQualityALPNRoundTrip(t, []string{"h2", "http/1.1"}, "")
	})
	t.Run("h2/chrome", func(t *testing.T) {
		runStreamQualityALPNRoundTrip(t, []string{"h2", "http/1.1"}, "chrome")
	})
	t.Run("http11/stdlib", func(t *testing.T) {
		runStreamQualityALPNRoundTrip(t, []string{"http/1.1"}, "")
	})
}
