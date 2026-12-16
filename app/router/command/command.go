package command

import (
	"context"
	"strings"
	"time"

	"github.com/xtls/xray-core/app/commander"
	"github.com/xtls/xray-core/app/router"
	"github.com/xtls/xray-core/app/routing"
	"github.com/xtls/xray-core/app/stats"
	"github.com/xtls/xray-core/common/cmdarg"
	"github.com/xtls/xray-core/common/errors"
	cserial "github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/core/runtime"
	"google.golang.org/grpc"
)

// routingServer is an implementation of RoutingService.
type routingServer struct {
	router       *router.Router
	routingStats stats.Channel
	loadConfig   func(format string, files []string) (*router.Config, error)
}

func (s *routingServer) GetBalancerInfo(ctx context.Context, request *GetBalancerInfoRequest) (*GetBalancerInfoResponse, error) {
	ret := &GetBalancerInfoResponse{Balancer: &BalancerMsg{}}
	if !s.router.Enabled() {
		return ret, nil
	}
	override, err := s.router.GetOverrideTarget(request.GetTag())
	if err != nil {
		return nil, err
	}
	ret.Balancer.Override = &OverrideInfo{Target: override}
	targets, err := s.router.GetPrincipleTarget(request.GetTag())
	if err != nil {
		errors.LogInfoInner(ctx, err, "unable to obtain principle target")
	} else {
		ret.Balancer.PrincipleTarget = &PrincipleTargetInfo{Tag: targets}
	}
	return ret, nil
}

func (s *routingServer) OverrideBalancerTarget(ctx context.Context, request *OverrideBalancerTargetRequest) (*OverrideBalancerTargetResponse, error) {
	if !s.router.Enabled() {
		return nil, errors.New("unsupported router implementation")
	}
	return &OverrideBalancerTargetResponse{}, s.router.SetOverrideTarget(request.BalancerTag, request.Target)
}

func (s *routingServer) AddRule(ctx context.Context, request *AddRuleRequest) (*AddRuleResponse, error) {
	return &AddRuleResponse{}, s.router.AddRule(request.Config, request.ShouldAppend)
}

func loadRoutingConfigFiles(files []string) (cmdarg.Arg, error) {
	configFiles := make(cmdarg.Arg, 0, len(files))
	for _, file := range files {
		file = strings.TrimSpace(file)
		switch {
		case file == "":
			continue
		case file == "stdin:":
			return nil, errors.New("routing reload via API does not support stdin")
		case strings.Contains(file, "://"):
			return nil, errors.New("routing reload via API does not support remote config URLs: ", file)
		default:
			configFiles = append(configFiles, file)
		}
	}
	if len(configFiles) == 0 {
		return nil, errors.New("no local config files available for routing reload")
	}
	return configFiles, nil
}

func (s *routingServer) ReloadRoutingConfig(ctx context.Context, request *ReloadRoutingConfigRequest) (*ReloadRoutingConfigResponse, error) {
	if s.loadConfig == nil {
		return nil, errors.New("routing reload is not supported by this instance")
	}
	format := strings.TrimSpace(request.GetFormat())
	if format == "" {
		format = "auto"
	}
	configFiles, err := loadRoutingConfigFiles(request.GetConfigFiles())
	if err != nil {
		return nil, err
	}
	routingConfig, err := s.loadConfig(format, configFiles)
	if err != nil {
		return nil, err
	}
	return &ReloadRoutingConfigResponse{}, s.router.AddRule(cserial.ToTypedMessage(routingConfig), false)
}

func (s *routingServer) RemoveRule(ctx context.Context, request *RemoveRuleRequest) (*RemoveRuleResponse, error) {
	return &RemoveRuleResponse{}, s.router.RemoveRule(request.RuleTag)
}

func (s *routingServer) ListRule(ctx context.Context, request *ListRuleRequest) (*ListRuleResponse, error) {
	response := &ListRuleResponse{}
	for _, route := range s.router.ListRule() {
		response.Rules = append(response.Rules, &ListRuleItem{
			Tag:     route.GetOutboundTag(),
			RuleTag: route.GetRuleTag(),
		})
	}
	return response, nil
}

// NewRoutingServer creates a statistics service with statistics manager.
func NewRoutingServer(router *router.Router, routingStats stats.Channel, loadConfig func(format string, files []string) (*router.Config, error)) RoutingServiceServer {
	return &routingServer{
		router:       router,
		routingStats: routingStats,
		loadConfig:   loadConfig,
	}
}

func (s *routingServer) TestRoute(ctx context.Context, request *TestRouteRequest) (*RoutingContext, error) {
	if request.RoutingContext == nil {
		return nil, errors.New("Invalid routing request.")
	}
	route, err := s.router.PickRoute(AsRoutingContext(request.RoutingContext))
	if err != nil {
		return nil, err
	}
	if request.PublishResult && s.routingStats != nil {
		publishCtx, _ := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Second)
		s.routingStats.Publish(publishCtx, route)
	}
	return AsProtobufMessage(request.FieldSelectors)(route), nil
}

func (s *routingServer) SubscribeRoutingStats(request *SubscribeRoutingStatsRequest, stream RoutingService_SubscribeRoutingStatsServer) error {
	if s.routingStats == nil {
		return errors.New("Routing statistics not enabled.")
	}
	genMessage := AsProtobufMessage(request.FieldSelectors)
	subscriber, err := stats.SubscribeRunnableChannel(s.routingStats)
	if err != nil {
		return err
	}
	defer stats.UnsubscribeClosableChannel(s.routingStats, subscriber)
	for {
		select {
		case value, ok := <-subscriber:
			if !ok {
				return errors.New("Upstream closed the subscriber channel.")
			}
			route, ok := value.(routing.Route)
			if !ok {
				return errors.New("Upstream sent malformed statistics.")
			}
			err := stream.Send(genMessage(route))
			if err != nil {
				return err
			}
		case <-stream.Context().Done():
			return stream.Context().Err()
		}
	}
}

func (s *routingServer) mustEmbedUnimplementedRoutingServiceServer() {}

type service struct {
	router     *router.Router
	loadConfig func(format string, files []string) (*router.Config, error)
}

func (s *service) Register(server *grpc.Server) {
	rs := NewRoutingServer(s.router, nil, s.loadConfig)
	RegisterRoutingServiceServer(server, rs)

	// For compatibility purposes
	vCoreDesc := RoutingService_ServiceDesc
	vCoreDesc.ServiceName = "v2ray.core.app.router.command.RoutingService"
	server.RegisterService(&vCoreDesc, rs)
}

func NewService(ctx context.Context, _ *Config) (commander.Service, error) {
	rt := runtime.MustFromContext(ctx)
	return &service{router: rt.Router, loadConfig: rt.LoadRoutingConfig}, nil
}
