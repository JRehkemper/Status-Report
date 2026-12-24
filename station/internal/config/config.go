package config

import "github.com/jrehkemper/status-report/station/internal/domain"

type Config struct {
	Rules []domain.Rule
}

func New() *Config {
	config := &Config{}
	config.fetchRules()
	return config
}

func (c *Config) fetchRules() {
	// TODO: rules should be fetched from the database
	c.Rules = []domain.Rule{{
		Method:          "PING",
		TargetHost:      "1.1.1.1",
		IntervalSeconds: 1,
	}}
}
