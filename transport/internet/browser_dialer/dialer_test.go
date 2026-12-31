package browser_dialer

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/xtls/xray-core/common/websocket"
)

type singleConnListener struct {
	ch   chan net.Conn
	once sync.Once
}

func (l *singleConnListener) Accept() (net.Conn, error) {
	c, ok := <-l.ch
	if !ok {
		return nil, net.ErrClosed
	}
	return c, nil
}

func (l *singleConnListener) Close() error {
	l.once.Do(func() { close(l.ch) })
	return nil
}

func (l *singleConnListener) Addr() net.Addr { return &net.TCPAddr{} }

func upgradePipePair(t *testing.T, wrapServer func(net.Conn) net.Conn) (clientRaw net.Conn, serverWS *websocket.Conn) {
	t.Helper()
	c1, c2 := net.Pipe()
	if wrapServer != nil {
		c2 = wrapServer(c2)
	}
	ln := &singleConnListener{ch: make(chan net.Conn, 1)}
	ln.ch <- c2
	wsCh := make(chan *websocket.Conn, 1)
	errCh := make(chan error, 1)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Upgrade(w, r, "")
		if err != nil {
			errCh <- err
			return
		}
		wsCh <- ws
	})}
	go srv.Serve(ln)
	t.Cleanup(func() {
		_ = ln.Close()
		_ = srv.Close()
	})

	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	req := "GET /websocket HTTP/1.1\r\nHost: localhost\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + key + "\r\n\r\n"
	if _, err := io.WriteString(c1, req); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c1), nil)
	if err != nil || resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("upgrade response: status=%v err=%v", resp, err)
	}
	select {
	case err := <-errCh:
		t.Fatal(err)
		return nil, nil
	case ws := <-wsCh:
		return c1, ws
	}
}

func maskedFrame(op byte, payload []byte) []byte {
	mask := [4]byte{0x12, 0x34, 0x56, 0x78}
	frame := make([]byte, 0, 6+len(payload))
	frame = append(frame, 0x80|op, 0x80|byte(len(payload)), mask[0], mask[1], mask[2], mask[3])
	for i, b := range payload {
		frame = append(frame, b^mask[i%4])
	}
	return frame
}

func TestCheckOKHandlesSplitFrameWithoutConsumingNextFrame(t *testing.T) {
	clientRaw, serverWS := upgradePipePair(t, nil)
	defer clientRaw.Close()
	defer serverWS.Close()

	okFrame := maskedFrame(0x1, []byte("ok"))
	dataFrame := maskedFrame(0x2, []byte("payload"))
	go func() {
		for _, b := range okFrame {
			_, _ = clientRaw.Write([]byte{b})
		}
		_, _ = clientRaw.Write(dataFrame)
	}()

	if err := CheckOK(serverWS); err != nil {
		t.Fatalf("CheckOK failed on split ok frame: %v", err)
	}
	got := make([]byte, len("payload"))
	if _, err := io.ReadFull(serverWS, got); err != nil {
		t.Fatalf("reading next frame failed: %v", err)
	}
	if !bytes.Equal(got, []byte("payload")) {
		t.Fatalf("next frame corrupted: got %q, want %q", got, "payload")
	}
}

type failOnSecondWriteConn struct {
	net.Conn
	writes atomic.Int32
	closed atomic.Bool
}

func (c *failOnSecondWriteConn) Write(p []byte) (int, error) {
	// Write 1: HTTP 101 response; Write 2: task JSON; Write 3: payload (fail here).
	if c.writes.Add(1) >= 3 {
		return 0, errors.New("injected write error")
	}
	return c.Conn.Write(p)
}

func (c *failOnSecondWriteConn) Close() error {
	c.closed.Store(true)
	return c.Conn.Close()
}

func TestDialWithBodyClosesConnOnWriteFailure(t *testing.T) {
	var tracker *failOnSecondWriteConn
	clientRaw, serverWS := upgradePipePair(t, func(c net.Conn) net.Conn {
		tracker = &failOnSecondWriteConn{Conn: c}
		return tracker
	})
	defer clientRaw.Close()

	prevConns := conns
	conns = make(chan *websocket.Conn, 1)
	conns <- serverWS
	t.Cleanup(func() { conns = prevConns })

	go func() {
		// Consume task JSON frame written by dialTask, then reply "ok".
		buf := make([]byte, 256)
		_, _ = clientRaw.Read(buf)
		_, _ = clientRaw.Write(maskedFrame(0x1, []byte("ok")))
	}()

	err := dialWithBody("POST", "https://example.com", nil, nil, []byte("body"))
	if err == nil {
		t.Fatal("expected dialWithBody to fail on payload write error")
	}
	if !tracker.closed.Load() {
		t.Fatal("expected dialWithBody to close conn when payload write fails")
	}
}
