package main

import "github.com/caarlos0/env/v6"

type LLMConfig struct {
	Model        string `env:"LLM_MODEL"`
	URL          string `env:"LLM_URL"`
	Key          string `env:"LLM_KEY"`
}

func loadLLMConfig() (LLMConfig, error) {
	var config LLMConfig
	err := env.Parse(&config)
	return config, err
}
