package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/template"
	"unicode"
)

//go:embed plan_summary.tmpl
var planSummarySource string

var planSummaryTemplate = template.Must(template.New("plan_summary").Funcs(template.FuncMap{
	"listNumber": func(index int) int { return index + 1 },
}).Parse(planSummarySource))

type planChange struct {
	Actions   []string        `json:"actions"`
	Importing json.RawMessage `json:"importing"`
}

type planResourceChange struct {
	ModuleAddress   string          `json:"module_address"`
	PreviousAddress string          `json:"previous_address"`
	Type            string          `json:"type"`
	Name            string          `json:"name"`
	ProviderName    string          `json:"provider_name"`
	Index           json.RawMessage `json:"index"`
	Change          planChange      `json:"change"`
}

type summaryEntry struct {
	Name     string
	LineItem []string
}

type summarySection struct {
	Entries []summaryEntry
	count   int
	modules map[string]int
}

func (section *summarySection) add(module, label string) {
	section.count++
	if module == "" {
		section.Entries = append(section.Entries, summaryEntry{Name: label})
		return
	}
	if section.modules == nil {
		section.modules = make(map[string]int)
	}
	index, exists := section.modules[module]
	if !exists {
		index = len(section.Entries)
		section.modules[module] = index
		section.Entries = append(section.Entries, summaryEntry{Name: "Module " + strings.TrimPrefix(module, "module.")})
	}
	section.Entries[index].LineItem = append(section.Entries[index].LineItem, label)
}

type planSummary struct {
	Overview                                           string
	Additions, Updates, Replacements, Destroyed, Other summarySection
}

func writePlanSummary(out io.Writer, data []byte) error {
	var plan struct {
		FormatVersion   string                `json:"format_version"`
		ResourceChanges []planResourceChange  `json:"resource_changes"`
		OutputChanges   map[string]planChange `json:"output_changes"`
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		return err
	}
	if !strings.HasPrefix(plan.FormatVersion, "1.") {
		return fmt.Errorf("unsupported Terraform plan JSON format version %q", plan.FormatVersion)
	}

	var summary planSummary
	for _, resource := range plan.ResourceChanges {
		var section *summarySection
		var notes []string
		switch actions := strings.Join(resource.Change.Actions, ","); actions {
		case "create":
			section = &summary.Additions
		case "update":
			section = &summary.Updates
		case "delete,create", "create,delete":
			section = &summary.Replacements
		case "delete":
			section = &summary.Destroyed
		case "noop", "no-op":
			section = &summary.Other
		case "read":
			section = &summary.Other
			notes = append(notes, "read")
		case "forget":
			section = &summary.Other
			notes = append(notes, "remove from state")
		case "forget,create":
			section = &summary.Other
			notes = append(notes, "remove from state and create")
		default:
			return fmt.Errorf("unsupported Terraform resource actions %q for %s", resource.Change.Actions, resource.Name)
		}
		if len(resource.Change.Importing) > 0 && string(resource.Change.Importing) != "null" {
			notes = append(notes, "import")
		}
		if resource.PreviousAddress != "" {
			notes = append(notes, "move")
		}
		if section == &summary.Other && len(notes) == 0 {
			continue
		}
		label := resource.displayName()
		if len(notes) > 0 {
			label += " — " + strings.Join(notes, ", ")
		}
		section.add(resource.ModuleAddress, label)
	}

	var outputNames []string
	for name := range plan.OutputChanges {
		outputNames = append(outputNames, name)
	}
	slices.Sort(outputNames)
	for _, name := range outputNames {
		actions := plan.OutputChanges[name].Actions
		if len(actions) == 1 && actions[0] == "no-op" {
			continue
		}
		summary.Other.add("", fmt.Sprintf("Output %s — %s", name, strings.Join(actions, ", ")))
	}

	if summary.Additions.count+summary.Updates.count+summary.Replacements.count+summary.Destroyed.count+summary.Other.count == 0 {
		summary.Overview = "No planned changes."
	} else {
		summary.Overview = fmt.Sprintf("%d to add, %d to update, %d to replace, %d to destroy.",
			summary.Additions.count, summary.Updates.count, summary.Replacements.count, summary.Destroyed.count)
		if count := summary.Other.count; count > 0 {
			summary.Overview += fmt.Sprintf(" Other changes: %d.", count)
		}
	}
	return planSummaryTemplate.Execute(out, summary)
}

func (resource planResourceChange) displayName() string {
	knownNames := map[string]string{
		"aws_ecr_repository":       "Elastic Container Registry Repository",
		"aws_ecr_lifecycle_policy": "Elastic Container Registry Lifecycle Policy",
		"aws_iam_role":             "IAM Role",
		"aws_s3_bucket":            "S3 Bucket",
		"aws_subnet":               "Subnet",
	}
	label, known := knownNames[resource.Type]
	if !known {
		provider := resource.ProviderName[strings.LastIndex(resource.ProviderName, "/")+1:]
		resourceType := strings.TrimPrefix(resource.Type, provider+"_")
		words := strings.FieldsFunc(resourceType, func(r rune) bool { return r == '_' || r == '-' })
		for i, word := range words {
			letters := []rune(word)
			letters[0] = unicode.ToUpper(letters[0])
			words[i] = string(letters)
		}
		label = strings.Join(words, " ")
	}
	name := resource.Name
	if len(resource.Index) > 0 && string(resource.Index) != "null" {
		name += "[" + string(resource.Index) + "]"
	}
	return fmt.Sprintf("%s (%s)", label, name)
}
