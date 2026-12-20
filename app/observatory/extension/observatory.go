// Package extension holds the optional observability contracts shared by the
// dispatcher, transport and observatory layers. Keep this package free of
// app-level imports: session and transport depend on it.
package extension

import "context"

// OutboundSignalKind 描述真实业务链路里可直接映射成健康状态的事件类型。
type OutboundSignalKind string

const (
	OutboundSignalDialFailure          OutboundSignalKind = "dial_failure"
	OutboundSignalPreRelayProxyFailure OutboundSignalKind = "pre_relay_proxy_failure"
	OutboundSignalDialSuccess          OutboundSignalKind = "dial_success"
	OutboundSignalRelaySuccess         OutboundSignalKind = "relay_success"
)

// OutboundSignal 是业务路径回灌到 observatory 的最小事件单元。
type OutboundSignal struct {
	OutboundTag string
	Kind        OutboundSignalKind
	Reason      string
	DelayMs     int64
	// Cause 保留产生失败信号的原始错误，供 observatory 区分线路故障与本端优雅关闭。
	Cause error
}

// OutboundSignalReporter 是 observatory 的可选扩展接口。
// dispatcher 直接对现有 observatory 做 type assertion，避免新增 feature 注册类型。
type OutboundSignalReporter interface {
	ReportOutboundSignal(signal *OutboundSignal)
}

type probeContextKey struct{}

// WithProbeContext 标记主动健康检查上下文，避免探测流量反灌业务 runtimeFeedbackOverlay。
func WithProbeContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, probeContextKey{}, true)
}

// IsProbeContext 判断当前上下文是否来自主动健康检查。
func IsProbeContext(ctx context.Context) bool {
	probe, _ := ctx.Value(probeContextKey{}).(bool)
	return probe
}
