package main

import (
	"bytes"
	"strings"
	"testing"

	llmgraphtool "github.com/sangjinsu/eino-learning/internal/llm/graphtool"
)

func TestPrintResultShowsGraphToolTrace(t *testing.T) {
	result := &cliResult{
		Question:       "Use devops_triage for checkout prod 500s.",
		AvailableTools: []string{llmgraphtool.TriageToolName},
		ToolInputShape: `{"symptom":"...","service":"...","environment":"..."}`,
		FinalAnswer:    "checkout in prod is critical; check deploy and rollback.",
	}

	var out bytes.Buffer
	printResult(&out, result)

	got := out.String()
	for _, want := range []string{
		"graph tool agent:",
		"question:",
		"Use devops_triage for checkout prod 500s.",
		"registered tools:",
		"- devops_triage",
		"graph tool input shape:",
		`{"symptom":"...","service":"...","environment":"..."}`,
		"final answer:",
		"checkout in prod is critical; check deploy and rollback.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output missing %q\noutput:\n%s", want, got)
		}
	}
}
