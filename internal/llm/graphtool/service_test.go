package graphtool

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestTriageGraphToolClassifiesCriticalProductionIncident(t *testing.T) {
	ctx := context.Background()
	tool, err := NewTriageGraphTool(ctx)
	if err != nil {
		t.Fatalf("NewTriageGraphTool returned error: %v", err)
	}

	info, err := tool.Info(ctx)
	if err != nil {
		t.Fatalf("Info returned error: %v", err)
	}
	if info.Name != TriageToolName {
		t.Fatalf("tool name = %q, want %q", info.Name, TriageToolName)
	}

	outputJSON, err := tool.InvokableRun(ctx, `{"symptom":"checkout 500 errors increased after deploy","service":"checkout","environment":"prod"}`)
	if err != nil {
		t.Fatalf("InvokableRun returned error: %v", err)
	}

	var output TriageOutput
	if err := json.Unmarshal([]byte(outputJSON), &output); err != nil {
		t.Fatalf("output JSON = %q, unmarshal error: %v", outputJSON, err)
	}
	if output.Severity != SeverityCritical {
		t.Fatalf("severity = %q, want %q", output.Severity, SeverityCritical)
	}
	if output.Service != "checkout" {
		t.Fatalf("service = %q, want checkout", output.Service)
	}
	if output.Environment != "prod" {
		t.Fatalf("environment = %q, want prod", output.Environment)
	}
	if !contains(output.NextActions, "Check the latest checkout deployment and rollback plan.") {
		t.Fatalf("next actions = %#v, want deployment rollback action", output.NextActions)
	}
	if !strings.Contains(output.Summary, "checkout") || !strings.Contains(output.Summary, "critical") {
		t.Fatalf("summary = %q, want service and severity", output.Summary)
	}
}

func TestTriageGraphToolDefaultsMissingFieldsForLowRiskSignal(t *testing.T) {
	ctx := context.Background()
	tool, err := NewTriageGraphTool(ctx)
	if err != nil {
		t.Fatalf("NewTriageGraphTool returned error: %v", err)
	}

	outputJSON, err := tool.InvokableRun(ctx, `{"symptom":"staging warning log spike"}`)
	if err != nil {
		t.Fatalf("InvokableRun returned error: %v", err)
	}

	var output TriageOutput
	if err := json.Unmarshal([]byte(outputJSON), &output); err != nil {
		t.Fatalf("output JSON = %q, unmarshal error: %v", outputJSON, err)
	}
	if output.Severity != SeverityLow {
		t.Fatalf("severity = %q, want %q", output.Severity, SeverityLow)
	}
	if output.Service != "unknown-service" {
		t.Fatalf("service = %q, want unknown-service", output.Service)
	}
	if output.Environment != "unknown-env" {
		t.Fatalf("environment = %q, want unknown-env", output.Environment)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
