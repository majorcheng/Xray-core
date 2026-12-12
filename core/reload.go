package core

import (
	"github.com/xtls/xray-core/app/router"
	"github.com/xtls/xray-core/common/errors"
)

// extractRoutingConfig picks the router app section from a full config so the
// routing service can reload rules without importing this package.
// A config without a router app yields an empty rule set, matching startup
// semantics where no routing rules exist.
func extractRoutingConfig(config *Config) (*router.Config, error) {
	if config == nil {
		return nil, errors.New("config is nil")
	}

	for _, appConfig := range config.App {
		if appConfig == nil {
			continue
		}
		instance, err := appConfig.GetInstance()
		if err != nil {
			return nil, err
		}
		if routingConfig, ok := instance.(*router.Config); ok {
			return routingConfig, nil
		}
	}

	return &router.Config{}, nil
}
