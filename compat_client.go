package main

import (
	"context"

	"github.com/zendev-sh/goai"
	"github.com/zendev-sh/goai/provider/compat"
	"github.com/mahopon/tf-deployment/prompts"
)

type CompatClient struct {
	config LLMConfig
	SystemPrompt string
}


func (client *CompatClient) Ask(prompt string) (string, error) {
	model := compat.Chat(
		client.config.Model,
		compat.WithBaseURL(client.config.URL),
		compat.WithAPIKey(client.config.Key),
	)

	result, err := goai.GenerateObject[prompts.PlanSummary](
		context.Background(),
		model,
		goai.WithSystem(client.SystemPrompt),
		goai.WithPrompt(prompt),
		// goai.WithTemperature(0.8),
		// goai.WithTopP(0.8),
		goai.WithSchemaName("terraform_plan_summary"),
	)
	if err != nil {
		return "", err
	}
	templatedPlan, nil := prompts.RenderSummaryResponse(result.Object)
	if err != nil {
		return "", err
	}
	return templatedPlan, nil
}
