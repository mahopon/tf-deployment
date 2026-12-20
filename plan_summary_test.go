package main

import (
	"strings"
	"testing"
)

func TestWritePlanSummary(t *testing.T) {
	const plan = `{
		"format_version": "1.2",
		"resource_changes": [
			{"module_address":"module.registry[0]","type":"aws_ecr_repository","name":"catalog","change":{"actions":["create"]}},
			{"module_address":"module.registry[0]","type":"aws_ecr_lifecycle_policy","name":"cleanup","change":{"actions":["create"]}},
			{"module_address":"module.registry[1]","type":"aws_ecr_repository","name":"catalog","change":{"actions":["create"]}},
			{"type":"aws_iam_role","name":"publisher","change":{"actions":["update"]}},
			{"type":"aws_subnet","name":"edge","index":0,"change":{"actions":["delete","create"]}},
			{"type":"aws_subnet","name":"edge","index":"west","change":{"actions":["create","delete"]}},
			{"type":"aws_s3_bucket","name":"archive","change":{"actions":["delete"]}},
			{"type":"aws_s3_bucket","name":"untouched","change":{"actions":["no-op"]}},
			{"type":"aws_vpc_endpoint","name":"lookup","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["read"]}}
		],
		"output_changes": {"endpoint": {"actions":["update"],"after":"do not print"}}
	}`
	var rendered strings.Builder
	if err := writePlanSummary(&rendered, []byte(plan)); err != nil {
		t.Fatal(err)
	}
	const want = `---
Overview
---

3 to add, 1 to update, 2 to replace, 1 to destroy. Other changes: 2.
---
Additions
---

1. Module registry[0]
	- Elastic Container Registry Repository (catalog)
	- Elastic Container Registry Lifecycle Policy (cleanup)
2. Module registry[1]
	- Elastic Container Registry Repository (catalog)

---
Updates
---

1. IAM Role (publisher)

---
Replacements
---

1. Subnet (edge[0])
2. Subnet (edge["west"])

---
Destroyed
---

1. S3 Bucket (archive)

---
Other Changes
---

1. Vpc Endpoint (lookup) — read
2. Output endpoint — update
`
	if got := rendered.String(); strings.TrimSpace(got) != strings.TrimSpace(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestWritePlanSummaryNoChanges(t *testing.T) {
	var rendered strings.Builder
	if err := writePlanSummary(&rendered, []byte(`{"format_version":"1.2"}`)); err != nil {
		t.Fatal(err)
	}
	if got := rendered.String(); !strings.Contains(got, "No planned changes.") || strings.Contains(got, "Other Changes") {
		t.Errorf("unexpected summary: %q", got)
	}
}
