package splithttp

import (
	"context"
	"crypto/rand"
	gotls "crypto/tls"
	"net/http"
	"runtime"
	"time"

	"github.com/apernet/quic-go"
	"github.com/apernet/quic-go/http3"
	goreality "github.com/xtls/reality"
	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/hysteria/congestion/bbr"
	"github.com/xtls/xray-core/transport/internet/reality"
	"github.com/xtls/xray-core/transport/internet/tls"
)

// listenTCP creates the TCP or Unix listener and wraps it with TLS and REALITY.
// tcpALPN is the ALPN list without "h3", so a client cannot negotiate h3 on TCP.
func (l *Listener) listenTCP(ctx context.Context, address net.Address, port net.Port, streamSettings *internet.MemoryStreamConfig, tlsConfig *gotls.Config, tcpALPN []string) error {
	var addr net.Addr
	if port == net.Port(0) { // unix
		addr = &net.UnixAddr{Name: address.Domain(), Net: "unix"}
	} else { // tcp
		addr = &net.TCPAddr{IP: address.IP(), Port: int(port)}
	}
	var err error
	if streamSettings.FinalMask != nil {
		l.listener, err = streamSettings.FinalMask.Listen(ctx, addr)
	} else {
		l.listener, err = internet.ListenSystem(ctx, addr, streamSettings.SocketSettings)
	}
	if err != nil {
		return errors.New("failed to listen ", addr.Network(), " for XHTTP on ", address, ":", port).Base(err)
	}
	errors.LogInfo(ctx, "listening ", addr.Network(), " for XHTTP on ", address, ":", port)

	// Only stream settings that configure TLS carry a usable config; the empty
	// fallback from getTLSConfig() marks a plaintext listener.
	if tls.ConfigFromStreamSettings(streamSettings) != nil {
		tlsConfig.NextProtos = tcpALPN
		l.listener = gotls.NewListener(l.listener, tlsConfig)
	}
	if config := reality.ConfigFromStreamSettings(streamSettings); config != nil {
		l.listener = goreality.NewListener(l.listener, config.GetREALITYConfig())
	}
	return nil
}

// listenQUIC creates the UDP listener and the HTTP/3 server. The QUIC TLS
// config is forced to the h3 ALPN, because QUIC requires it.
func (l *Listener) listenQUIC(ctx context.Context, address net.Address, port net.Port, streamSettings *internet.MemoryStreamConfig, tlsConfig *gotls.Config, handler http.Handler) (*quic.Transport, net.PacketConn, error) {
	var pktConn net.PacketConn
	var err error
	if streamSettings.FinalMask != nil {
		pktConn, err = streamSettings.FinalMask.ListenPacket(context.Background(), &net.UDPAddr{IP: address.IP(), Port: int(port)})
	} else {
		pktConn, err = internet.ListenSystemPacket(context.Background(), &net.UDPAddr{IP: address.IP(), Port: int(port)}, streamSettings.SocketSettings)
	}
	if err != nil {
		return nil, nil, errors.New("failed to listen UDP for XHTTP/3 on ", address, ":", port).Base(err)
	}

	quicParams := streamSettings.QuicParams
	if quicParams == nil {
		quicParams = &internet.QuicParams{
			BbrProfile: string(bbr.ProfileStandard),
		}
	}

	quicConfig := &quic.Config{
		InitialStreamReceiveWindow:     quicParams.InitStreamReceiveWindow,
		MaxStreamReceiveWindow:         quicParams.MaxStreamReceiveWindow,
		InitialConnectionReceiveWindow: quicParams.InitConnReceiveWindow,
		MaxConnectionReceiveWindow:     quicParams.MaxConnReceiveWindow,
		MaxIdleTimeout:                 time.Duration(quicParams.MaxIdleTimeout) * time.Second,
		MaxIncomingStreams:             quicParams.MaxIncomingStreams,
		DisablePathMTUDiscovery:        quicParams.DisablePathMtuDiscovery || (runtime.GOOS != "linux" && runtime.GOOS != "windows" && runtime.GOOS != "darwin"),
	}

	var k *quic.StatelessResetKey
	if !quicParams.DisableStatelessReset {
		k = &quic.StatelessResetKey{}
		common.Must2(rand.Read((*k)[:]))
	}

	tr := &quic.Transport{Conn: pktConn, DisableGSO: quicParams.DisableGSO, StatelessResetKey: k}

	h3TLSConfig := tlsConfig.Clone()
	h3TLSConfig.NextProtos = []string{"h3"}
	h3listener, err := tr.ListenEarly(h3TLSConfig, quicConfig)
	if err != nil {
		_ = tr.Close()
		_ = pktConn.Close()
		return nil, nil, errors.New("failed to listen QUIC for XHTTP/3 on ", address, ":", port).Base(err)
	}

	l.h3listener = &QListener{
		QUICListener: h3listener,
		quicParams:   quicParams,
	}
	l.h3server = &http3.Server{
		Handler: handler,
	}
	errors.LogInfo(ctx, "listening QUIC for XHTTP/3 on ", address, ":", port)
	return tr, pktConn, nil
}

// serveHTTP starts serving HTTP/1.1, h2 and h2c on the TCP listener.
func (l *Listener) serveHTTP(ctx context.Context, handler http.Handler, http2Config *http.HTTP2Config) {
	// server can handle both plaintext HTTP/1.1 and h2c
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	l.server = http.Server{
		Handler:           handler,
		ReadHeaderTimeout: time.Second * 4,
		MaxHeaderBytes:    l.config.GetNormalizedServerMaxHeaderBytes(),
		Protocols:         protocols,
		HTTP2:             http2Config,
	}
	go func() {
		if err := l.server.Serve(l.listener); err != nil {
			errors.LogErrorInner(ctx, err, "failed to serve HTTP for XHTTP")
		}
	}()
}

// serveQUIC starts serving HTTP/3 on the QUIC listener.
func (l *Listener) serveQUIC(ctx context.Context, tr *quic.Transport, pktConn net.PacketConn) {
	go func() {
		if err := l.h3server.ServeListener(l.h3listener); err != nil {
			errors.LogErrorInner(ctx, err, "failed to serve HTTP/3 for XHTTP/3")
		}
		_ = tr.Close()
		_ = pktConn.Close()
	}()
}
