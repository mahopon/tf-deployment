package prompts

import (
	_ "embed"
	"log"
	"strings"
	"sync"
	"text/template"
)

type ResourceDetails struct {
	Name     string   `json:"name" jsonschema:"description=Human-readable name of the module's primary service or resource type. For standalone resources include the declared name when available"`
	LineItem []string `json:"line_item" jsonschema:"description=Human-readable types and available declared names of module resources affected by this change. Empty for a standalone resource"`
}

type PlanSummary struct {
	Overview     string            `json:"overview" jsonschema:"description=One-sentence summary of the planned changes"`
	Additions    []ResourceDetails `json:"additions" jsonschema:"description=Terraform additions grouped by module with one entry per standalone resource"`
	Updates      []ResourceDetails `json:"updates" jsonschema:"description=In-place updates grouped by module with one entry per standalone resource"`
	Replacements []ResourceDetails `json:"replacements" jsonschema:"description=Resource replacements grouped by module with one entry per standalone resource"`
	Destroyed    []ResourceDetails `json:"deletions" jsonschema:"description=Resource deletions grouped by module with one entry per standalone resource"`
}

//go:embed summary.tmpl
var summarySource string

//go:embed summary_response.tmpl
var summaryResponse string

var summaryTemplate = sync.OnceValues(func() (*template.Template, error) {
	return template.New("summary.tmpl").Parse(summarySource)
})

var summaryResponseTemplate = sync.OnceValues(func() (*template.Template, error) {
	return template.New("summary_response.tmpl").Funcs(template.FuncMap{
		"listNumber": func(index int) int { return index + 1 },
	}).Parse(summaryResponse)
})

// RenderSummary formats a Terraform plan as a summary request.
func RenderSummary(plan string) (string, error) {
	tmpl, err := summaryTemplate()
	if err != nil {
		return "", err
	}

	var prompt strings.Builder
	if err := tmpl.Execute(&prompt, plan); err != nil {
		return "", err
	}
	return prompt.String(), nil
}

func RenderSummaryResponse(summary PlanSummary) (string, error) {
	tmpl, err := summaryResponseTemplate()
	if err != nil {
		return "", nil
	}

	var prompt strings.Builder
	if err := tmpl.Execute(&prompt, summary); err != nil {
		log.Printf("Error: %s", err.Error())
		return "", err
	}
	return prompt.String(), nil
}
