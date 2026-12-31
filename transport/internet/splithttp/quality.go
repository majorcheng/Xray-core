package splithttp

import (
	"context"
	gotls "crypto/tls"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/apernet/quic-go"
	"github.com/xtls/xray-core/app/observatory/extension"
)

var qualityConnectionSequence atomic.Uint64

type quicQuality struct {
	reporter  extension.OutboundQualityReporter
	id        uint64
	started   time.Time
	keepAlive bool
}

func beginQUICQuality(reporter extension.OutboundQualityReporter, keepAlive bool) *quicQuality {
	if reporter == nil || !reporter.Enabled() {
		return nil
	}
	q := &quicQuality{reporter: reporter, id: qualityConnectionSequence.Add(1), started: time.Now(), keepAlive: keepAlive}
	reporter.ReportTransport(extension.TransportQualityEvent{ID: q.id, Kind: extension.TransportQualityStarted})
	return q
}

func quicQualityFailureWithKeepAlive(err error, keepAlive bool) bool {
	if !keepAlive {
		var idle *quic.IdleTimeoutError
		if errors.As(err, &idle) {
			return false
		}
	}
	return quicQualityFailure(err)
}

func quicQualityFailure(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var applicationError *quic.ApplicationError
	if errors.As(err, &applicationError) {
		// H3_NO_ERROR=0x100；本地关闭 transport 不应成为线路故障。
		return applicationError.ErrorCode != 0 && applicationError.ErrorCode != 0x100
	}
	var transportError *quic.TransportError
	if errors.As(err, &transportError) {
		return transportError.ErrorCode != quic.NoError
	}
	// QUIC 的超时、重置和协商失败也包装 net.ErrClosed，须先识别具体故障。
	var timeout net.Error
	var reset *quic.StatelessResetError
	var version *quic.VersionNegotiationError
	if errors.As(err, &timeout) && timeout.Timeout() || errors.As(err, &reset) || errors.As(err, &version) {
		return true
	}
	return !errors.Is(err, net.ErrClosed)
}

func (q *quicQuality) failed(err error) {
	if q == nil {
		return
	}
	q.reporter.ReportTransport(extension.TransportQualityEvent{ID: q.id, Kind: extension.TransportQualityClosed, Failed: quicQualityFailureWithKeepAlive(err, q.keepAlive), Reason: err.Error()})
}

func quicQualitySample(conn *quic.Conn) extension.TransportQualitySample {
	s := conn.ConnectionStats()
	return extension.TransportQualitySample{
		SmoothedRTT: s.SmoothedRTT, LatestRTT: s.LatestRTT, RTTDeviation: s.MeanDeviation,
		PacketsSent: s.PacketsSent, PacketsLost: s.PacketsLost, PacketsRead: s.PacketsReceived,
		BytesSent: s.BytesSent, BytesLost: s.BytesLost,
	}
}

func (q *quicQuality) track(conn *quic.Conn) {
	if q == nil {
		return
	}
	q.reporter.ReportTransport(extension.TransportQualityEvent{
		ID: q.id, Kind: extension.TransportQualityAttached, Peer: conn.RemoteAddr().String(),
		Stats: func() extension.TransportQualitySample { return quicQualitySample(conn) },
	})
	// 每个物理连接一个生命周期观察者，和复用它的逻辑流数无关。
	go func() {
		handshake := false
		select {
		case <-conn.HandshakeComplete():
			handshake = true
		case <-conn.Context().Done():
			select {
			case <-conn.HandshakeComplete():
				handshake = true
			default:
			}
		}
		if handshake {
			q.reporter.ReportTransport(extension.TransportQualityEvent{ID: q.id, Kind: extension.TransportQualityHandshake, Duration: time.Since(q.started)})
			<-conn.Context().Done()
		}
		cause := context.Cause(conn.Context())
		reason := ""
		if cause != nil {
			reason = cause.Error()
		}
		sample := quicQualitySample(conn)
		q.reporter.ReportTransport(extension.TransportQualityEvent{ID: q.id, Kind: extension.TransportQualityClosed, Failed: quicQualityFailureWithKeepAlive(cause, q.keepAlive), Reason: reason, Sample: &sample})
	}()
}

// dialStreamWithQuality 为 XHTTP H2/H1.1 物理连接接入建连和异常关闭健康状态，不混入 QUIC 握手时延基线。
func dialStreamWithQuality(ctx context.Context, reporter extension.OutboundQualityReporter, dial func(context.Context) (net.Conn, error)) (net.Conn, error) {
	if reporter == nil || !reporter.Enabled() {
		return dial(ctx)
	}
	id := qualityConnectionSequence.Add(1)
	reporter.ReportTransport(extension.TransportQualityEvent{
		ID:                 id,
		Kind:               extension.TransportQualityStarted,
		SkipConnectLatency: true,
	})
	conn, err := dial(ctx)
	if err != nil {
		reporter.ReportTransport(extension.TransportQualityEvent{
			ID:     id,
			Kind:   extension.TransportQualityClosed,
			Failed: quicQualityFailure(err),
			Reason: err.Error(),
		})
		return nil, err
	}
	reporter.ReportTransport(extension.TransportQualityEvent{
		ID:   id,
		Kind: extension.TransportQualityHandshake,
	})
	wrapped := &streamQualityConn{Conn: conn, reporter: reporter, id: id}
	if stater, ok := conn.(tlsConnectionStater); ok {
		return &tlsStreamQualityConn{streamQualityConn: wrapped, stater: stater}, nil
	}
	return wrapped, nil
}

type tlsConnectionStater interface {
	ConnectionState() gotls.ConnectionState
}

type tlsStreamQualityConn struct {
	*streamQualityConn
	stater tlsConnectionStater
}

func (c *tlsStreamQualityConn) ConnectionState() gotls.ConnectionState {
	return c.stater.ConnectionState()
}

type streamQualityConn struct {
	net.Conn
	reporter  extension.OutboundQualityReporter
	id        uint64
	closed    atomic.Bool
	closeOnce sync.Once
	errMu     sync.Mutex
	ioErr     error
}

func isStreamQualityIOFailure(err error) bool {
	if err == nil || errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) ||
		errors.Is(err, io.ErrClosedPipe) || errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return true
}

func (c *streamQualityConn) noteIOError(err error) {
	if c.closed.Load() || !isStreamQualityIOFailure(err) {
		return
	}
	c.errMu.Lock()
	if c.ioErr == nil {
		c.ioErr = err
	}
	c.errMu.Unlock()
}

func (c *streamQualityConn) NoteTransportError(err error) {
	c.noteIOError(err)
}

func (c *streamQualityConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.noteIOError(err)
	return n, err
}

func (c *streamQualityConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	c.noteIOError(err)
	return n, err
}

func (c *streamQualityConn) Close() error {
	c.closed.Store(true)
	err := c.Conn.Close()
	c.closeOnce.Do(func() {
		c.errMu.Lock()
		ioErr := c.ioErr
		c.errMu.Unlock()
		reason := ""
		if ioErr != nil {
			reason = ioErr.Error()
		}
		c.reporter.ReportTransport(extension.TransportQualityEvent{
			ID:     c.id,
			Kind:   extension.TransportQualityClosed,
			Failed: ioErr != nil,
			Reason: reason,
		})
	})
	return err
}
