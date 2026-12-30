package router

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/xtls/xray-core/app/observatory"
	"github.com/xtls/xray-core/app/outbound"
	"github.com/xtls/xray-core/common/errors"
)

type Rule struct {
	Tag       string
	RuleTag   string
	Balancer  *Balancer
	Condition Condition
	Webhook   *WebhookNotifier
}

func (r *Rule) GetTag() (string, error) {
	if r.Balancer != nil {
		return r.Balancer.PickOutbound()
	}
	return r.Tag, nil
}

// Apply checks rule matching of current routing context.
func (r *Rule) Apply(ctx *Context) bool {
	return r.Condition.Apply(ctx)
}

func (rr *RoutingRule) BuildCondition() (Condition, error) {
	conds := NewConditionChan()

	if len(rr.LocalOs) > 0 {
		conds.Add(NewLocalOSMatcher(rr.LocalOs))
	}

	if len(rr.InboundTag) > 0 {
		conds.Add(NewInboundTagMatcher(rr.InboundTag))
	}

	if len(rr.Networks) > 0 {
		conds.Add(NewNetworkMatcher(rr.Networks))
	}

	if len(rr.Protocol) > 0 {
		conds.Add(NewProtocolMatcher(rr.Protocol))
	}

	if rr.PortList != nil {
		conds.Add(NewPortMatcher(rr.PortList, MatcherAsType_Target))
	}

	if rr.SourcePortList != nil {
		conds.Add(NewPortMatcher(rr.SourcePortList, MatcherAsType_Source))
	}

	if rr.LocalPortList != nil {
		conds.Add(NewPortMatcher(rr.LocalPortList, MatcherAsType_Local))
	}

	if rr.VlessRouteList != nil {
		conds.Add(NewPortMatcher(rr.VlessRouteList, MatcherAsType_VlessRoute))
	}

	if rr.UserLevelList != nil {
		matcher, err := NewUserLevelMatcher(rr.UserLevelList)
		if err != nil {
			return nil, err
		}
		conds.Add(matcher)
	}

	if len(rr.UserEmail) > 0 {
		conds.Add(NewUserMatcher(rr.UserEmail))
	}

	if len(rr.Attributes) > 0 {
		configuredKeys := make(map[string]*regexp.Regexp)
		for key, value := range rr.Attributes {
			configuredKeys[strings.ToLower(key)] = regexp.MustCompile(value)
		}
		conds.Add(&AttributeMatcher{configuredKeys})
	}

	if len(rr.Ip) > 0 {
		cond, err := NewIPMatcher(rr.Ip, MatcherAsType_Target)
		if err != nil {
			return nil, err
		}
		conds.Add(cond)
	}

	if len(rr.SourceIp) > 0 {
		cond, err := NewIPMatcher(rr.SourceIp, MatcherAsType_Source)
		if err != nil {
			return nil, err
		}
		conds.Add(cond)
	}

	if len(rr.LocalIp) > 0 {
		cond, err := NewIPMatcher(rr.LocalIp, MatcherAsType_Local)
		if err != nil {
			return nil, err
		}
		conds.Add(cond)
		errors.LogWarning(context.Background(), "Due to some limitations, in UDP connections, localIP is always equal to listen interface IP, so \"localIP\" rule condition does not work properly on UDP inbound connections that listen on all interfaces")
	}

	if len(rr.Domain) > 0 {
		cond, err := NewDomainMatcher(rr.Domain)
		if err != nil {
			return nil, err
		}
		conds.Add(cond)
	}

	if len(rr.Process) > 0 {
		conds.Add(NewProcessNameMatcher(rr.Process))
	}

	if conds.Len() == 0 {
		return nil, errors.New("this rule has no effective fields")
	}

	return conds, nil
}

// Build builds the balancing rule
func (br *BalancingRule) Build(ctx context.Context, ohm outbound.Manager, observer observatory.Observatory) (*Balancer, error) {
	strategy := strings.ToLower(br.Strategy)
	needsObserver := strategy == "leastping" || strategy == "leastload" ||
		(br.FallbackTag != "" && (strategy == "" || strategy == "random" || strategy == "roundrobin"))
	if needsObserver && observer == nil {
		return nil, errors.New("balancing strategy ", br.Strategy, " requires an observatory")
	}
	keepAllWhenDead := br.FallbackTag == ""
	switch strategy {
	case "leastping":
		return &Balancer{
			selectors:   br.OutboundSelector,
			strategy:    &LeastPingStrategy{ctx: ctx, observatory: observer},
			fallbackTag: br.FallbackTag,
			ohm:         ohm,
		}, nil
	case "roundrobin":
		return &Balancer{
			selectors:   br.OutboundSelector,
			strategy:    &RoundRobinStrategy{ctx: ctx, observatory: observer, keepAllWhenDead: keepAllWhenDead},
			fallbackTag: br.FallbackTag,
			ohm:         ohm,
		}, nil
	case "champion":
		settings := defaultChampionSettings()
		if br.StrategySettings != nil {
			i, err := br.StrategySettings.GetInstance()
			if err != nil {
				return nil, err
			}
			s, ok := i.(*StrategyChampionConfig)
			if !ok {
				return nil, errors.New("not a StrategyChampionConfig")
			}
			qualityMode, err := ParseChampionQualityMode(s.QualityMode)
			if err != nil {
				return nil, err
			}
			settings = ChampionSettings{
				CandidateObservationCount: int(s.CandidateObservationCount),
				PreferredObservationCount: int(s.PreferredObservationCount),
				HealthPingJitterScale:     float64(s.HealthPingJitterScale),
				PreferredMaxDelayGap:      time.Duration(s.PreferredMaxDelayGap),
				PreferredTag:              s.PreferredTag,
				QualityMode:               qualityMode,
			}.normalized()
		}
		champion := &ChampionStrategy{
			ctx:         ctx,
			FallbackTag: br.FallbackTag,
			BalancerTag: br.Tag,
			Settings:    settings,
		}
		champion.attachObservatory(observer)
		return &Balancer{
			selectors:   br.OutboundSelector,
			strategy:    champion,
			fallbackTag: br.FallbackTag,
			ohm:         ohm,
		}, nil
	case "leastload":
		i, err := br.StrategySettings.GetInstance()
		if err != nil {
			return nil, err
		}
		s, ok := i.(*StrategyLeastLoadConfig)
		if !ok {
			return nil, errors.New("not a StrategyLeastLoadConfig")
		}
		leastLoadStrategy := NewLeastLoadStrategy(s)
		leastLoadStrategy.ctx = ctx
		leastLoadStrategy.observer = observer
		return &Balancer{
			selectors:   br.OutboundSelector,
			ohm:         ohm,
			fallbackTag: br.FallbackTag,
			strategy:    leastLoadStrategy,
		}, nil
	case "random":
		fallthrough
	case "":
		return &Balancer{
			selectors:   br.OutboundSelector,
			ohm:         ohm,
			fallbackTag: br.FallbackTag,
			strategy:    &RandomStrategy{ctx: ctx, observatory: observer, keepAllWhenDead: keepAllWhenDead},
		}, nil
	default:
		return nil, errors.New("unrecognized balancer type")
	}
}
