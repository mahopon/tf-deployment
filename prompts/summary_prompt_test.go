package prompts

import (
	"encoding/json"
	"testing"
)

func TestRenderSummary(t *testing.T) {
	const plan = "  + example = \"{{.Value}}\"\nPlan: 1 to add.\n"
	const want = "Briefly summarize the following Terraform plan. Highlight additions, updates, replacements, and deletions.\n" +
		"Use human-readable service or resource type names throughout the summary, such as Elastic Container Registry for aws_ecr_repository. Omit Terraform addresses and provider type identifiers from the summary.\n" +
		"In each change category, use one entry per affected module instance. Set name to the module's primary service or resource type, inferred from the plan. In line_item, list the resources under that module affected by this category of change, using their human-readable types and including their declared names when available.\n" +
		"For a standalone resource in any category, set name to its human-readable resource type and include its declared name when available. Set line_item to an empty array.\n\n" + plan

	got, err := RenderSummary(plan)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("RenderSummary() = %q, want %q", got, want)
	}
}

func TestRenderSummaryResponse(t *testing.T) {
	const response = `{"overview":"The plan changes infrastructure.","additions":[
		{"name":"Elastic Container Registry","line_item":["Container Registry Repository (app)","Repository Lifecycle Policy (cleanup)"]},
		{"name":"Simple Storage Service","line_item":["S3 Bucket (assets)"]},
		{"name":"IAM Role (deployment)","line_item":[]}
	],"updates":[
		{"name":"Elastic Container Registry","line_item":["Repository Policy (app)"]}
	],"replacements":[
		{"name":"Virtual Private Cloud","line_item":["Subnet (public)"]}
	],"deletions":[
		{"name":"Simple Storage Service","line_item":["S3 Bucket (legacy)"]}
	]}`
	const want = "---\nOverview\n---\n\nThe plan changes infrastructure.\n" +
		"---\nAdditions\n---\n\n" +
		"1. Elastic Container Registry\n\t- Container Registry Repository (app)\n\t- Repository Lifecycle Policy (cleanup)\n" +
		"2. Simple Storage Service\n\t- S3 Bucket (assets)\n" +
		"3. IAM Role (deployment)\n\n" +
		"---\nUpdates\n---\n\n1. Elastic Container Registry\n\t- Repository Policy (app)\n\n" +
		"---\nReplacements\n---\n\n1. Virtual Private Cloud\n\t- Subnet (public)\n\n" +
		"---\nDestroyed\n---\n\n1. Simple Storage Service\n\t- S3 Bucket (legacy)\n\n"

	var summary PlanSummary
	if err := json.Unmarshal([]byte(response), &summary); err != nil {
		t.Fatal(err)
	}
	got, err := RenderSummaryResponse(summary)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("RenderSummaryResponse() = %q, want %q", got, want)
	}
}
