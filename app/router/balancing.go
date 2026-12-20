package router

import (
	"context"
	sync "sync"

	"github.com/xtls/xray-core/app/observatory"
	"github.com/xtls/xray-core/app/outbound"
	"github.com/xtls/xray-core/common/errors"
)

type BalancingStrategy interface {
	PickOutbound([]string) string
}

type BalancingPrincipleTarget interface {
	GetPrincipleTarget([]string) []string
}

type RoundRobinStrategy struct {
	ctx             context.Context
	observatory     observatory.Observatory
	keepAllWhenDead bool
	mu              sync.Mutex
	index           int
}

func (s *RoundRobinStrategy) GetPrincipleTarget(strings []string) []string {
	return strings
}

func (s *RoundRobinStrategy) PickOutbound(tags []string) string {
	if s.observatory != nil {
		observeReport, err := s.observatory.GetObservation(s.ctx)
		if err == nil {
			aliveTags := make([]string, 0)
			if result, ok := observeReport.(*observatory.ObservationResult); ok {
				status := result.Status
				statusMap := make(map[string]*observatory.OutboundStatus)
				for _, outboundStatus := range status {
					statusMap[outboundStatus.OutboundTag] = outboundStatus
				}
				for _, candidate := range tags {
					if outboundStatus, found := statusMap[candidate]; found {
						if outboundStatus.Alive {
							aliveTags = append(aliveTags, candidate)
						}
					} else {
						// unfound candidate is considered alive
						aliveTags = append(aliveTags, candidate)
					}
				}
				if len(aliveTags) > 0 || !s.keepAllWhenDead {
					tags = aliveTags
				}
			}
		}
	}

	n := len(tags)
	if n == 0 {
		// goes to fallbackTag
		return ""
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	tag := tags[s.index%n]
	s.index = (s.index + 1) % n
	return tag
}

type Balancer struct {
	selectors   []string
	strategy    BalancingStrategy
	ohm         outbound.Manager
	fallbackTag string

	override override
}

// inheritFrom 在路由热重载替换同名均衡组时保留人工覆盖与 champion 运行态。
func (b *Balancer) inheritFrom(old *Balancer) {
	if old == nil {
		return
	}
	if target := old.override.Get(); target != "" && (b.ohm == nil || b.ohm.GetHandler(target) != nil) {
		b.override.Put(target)
	}
	newChampion, okNew := b.strategy.(*ChampionStrategy)
	oldChampion, okOld := old.strategy.(*ChampionStrategy)
	if okNew && okOld {
		newChampion.inheritFrom(oldChampion, b.ohm, b.selectors)
	}
}

// PickOutbound picks the tag of a outbound
func (b *Balancer) PickOutbound() (string, error) {
	candidates, err := b.SelectOutbounds()
	if err != nil {
		if b.fallbackTag != "" {
			errors.LogInfo(context.Background(), "fallback to [", b.fallbackTag, "], due to error: ", err)
			return b.fallbackTag, nil
		}
		return "", err
	}
	var tag string
	if o := b.override.Get(); o != "" {
		tag = o
	} else {
		tag = b.strategy.PickOutbound(candidates)
	}
	if tag == "" {
		if b.fallbackTag != "" {
			errors.LogInfo(context.Background(), "fallback to [", b.fallbackTag, "], due to empty tag returned")
			return b.fallbackTag, nil
		}
		// will use default handler
		return "", errors.New("balancing strategy returns empty tag")
	}
	return tag, nil
}

// SelectOutbounds select outbounds with selectors of the Balancer
func (b *Balancer) SelectOutbounds() ([]string, error) {
	if b.ohm == nil {
		return nil, errors.New("outbound selector is unavailable")
	}
	return b.ohm.Select(b.selectors), nil
}

func (r *Router) GetPrincipleTarget(tag string) ([]string, error) {
	if b, ok := r.balancer(tag); ok {
		if s, ok := b.strategy.(BalancingPrincipleTarget); ok {
			candidates, err := b.SelectOutbounds()
			if err != nil {
				return nil, errors.New("unable to select outbounds").Base(err)
			}
			return s.GetPrincipleTarget(candidates), nil
		}
		return nil, errors.New("unsupported GetPrincipleTarget")
	}
	return nil, errors.New("cannot find tag")
}

func (r *Router) SetOverrideTarget(tag, target string) error {
	if b, ok := r.balancer(tag); ok {
		b.override.Put(target)
		return nil
	}
	return errors.New("cannot find tag")
}

func (r *Router) GetOverrideTarget(tag string) (string, error) {
	if b, ok := r.balancer(tag); ok {
		return b.override.Get(), nil
	}
	return "", errors.New("cannot find tag")
}

func (r *Router) balancer(tag string) (*Balancer, bool) {
	balancers := r.balancers.Load()
	if balancers == nil {
		return nil, false
	}
	balancer, ok := (*balancers)[tag]
	return balancer, ok
}
