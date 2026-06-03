package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sangjinsu/eino-learning/internal/llm/humanloop"
)

func TestPrintResultShowsApprovalTrace(t *testing.T) {
	result := &humanloop.RunResult{
		NeedsApproval: true,
		InterruptID:   "interrupt-123",
		PendingApproval: &humanloop.ApprovalRequest{
			Service:        "checkout",
			Environment:    "prod",
			Severity:       humanloop.SeverityCritical,
			ProposedAction: "Check the latest checkout deployment and rollback plan.",
			Reason:         "production customer-impacting failure signal",
		},
		Final: &humanloop.ApprovalResult{
			Status:         humanloop.StatusApproved,
			Service:        "checkout",
			Environment:    "prod",
			Reviewer:       "sre-oncall",
			ActionExecuted: true,
			Summary:        "sre-oncall approved Check the latest checkout deployment and rollback plan.",
		},
	}

	var out bytes.Buffer
	printResult(&out, result)

	got := out.String()
	for _, want := range []string{
		"human-in-the-loop:",
		"incident -> triage -> approval interrupt -> reviewer decision -> final result",
		"approval request:",
		"interrupt id: interrupt-123",
		"service: checkout",
		"environment: prod",
		"severity: critical",
		"proposed action: Check the latest checkout deployment and rollback plan.",
		"final result:",
		"status: approved",
		"action executed: true",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output missing %q\noutput:\n%s", want, got)
		}
	}
}
