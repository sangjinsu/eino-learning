package humanloop

import (
	"context"
	"strings"
	"testing"
)

func TestServiceInterruptsBeforeCriticalAction(t *testing.T) {
	ctx := context.Background()
	service := NewService()

	result, err := service.Start(ctx, IncidentInput{
		Symptom:     "checkout 500 errors increased after deploy",
		Service:     "checkout",
		Environment: "prod",
	}, "critical-checkout")
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	if !result.NeedsApproval {
		t.Fatalf("NeedsApproval = false, want true")
	}
	if result.InterruptID == "" {
		t.Fatalf("InterruptID is empty")
	}
	if result.PendingApproval == nil {
		t.Fatalf("PendingApproval is nil")
	}
	if result.PendingApproval.Severity != SeverityCritical {
		t.Fatalf("severity = %q, want %q", result.PendingApproval.Severity, SeverityCritical)
	}
	if result.PendingApproval.Service != "checkout" {
		t.Fatalf("service = %q, want checkout", result.PendingApproval.Service)
	}
	if !strings.Contains(result.PendingApproval.ProposedAction, "rollback") {
		t.Fatalf("proposed action = %q, want rollback action", result.PendingApproval.ProposedAction)
	}
}

func TestServiceResumesWithApprovedDecision(t *testing.T) {
	ctx := context.Background()
	service := NewService()

	start, err := service.Start(ctx, IncidentInput{
		Symptom:     "checkout 500 errors increased after deploy",
		Service:     "checkout",
		Environment: "prod",
	}, "approve-checkout")
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	resumed, err := service.Resume(ctx, "approve-checkout", start.InterruptID, ApprovalDecision{
		Approved: true,
		Reviewer: "sre-oncall",
		Reason:   "customer impact confirmed",
	})
	if err != nil {
		t.Fatalf("Resume returned error: %v", err)
	}

	if resumed.NeedsApproval {
		t.Fatalf("NeedsApproval = true, want false after resume")
	}
	if resumed.Final == nil {
		t.Fatalf("Final is nil")
	}
	if resumed.Final.Status != StatusApproved {
		t.Fatalf("status = %q, want %q", resumed.Final.Status, StatusApproved)
	}
	if resumed.Final.Reviewer != "sre-oncall" {
		t.Fatalf("reviewer = %q, want sre-oncall", resumed.Final.Reviewer)
	}
	if !resumed.Final.ActionExecuted {
		t.Fatalf("ActionExecuted = false, want true")
	}
}

func TestServiceResumesWithRejectedDecision(t *testing.T) {
	ctx := context.Background()
	service := NewService()

	start, err := service.Start(ctx, IncidentInput{
		Symptom:     "checkout 500 errors increased after deploy",
		Service:     "checkout",
		Environment: "prod",
	}, "reject-checkout")
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	resumed, err := service.Resume(ctx, "reject-checkout", start.InterruptID, ApprovalDecision{
		Approved: false,
		Reviewer: "incident-commander",
		Reason:   "rollback window is closed",
	})
	if err != nil {
		t.Fatalf("Resume returned error: %v", err)
	}

	if resumed.Final == nil {
		t.Fatalf("Final is nil")
	}
	if resumed.Final.Status != StatusRejected {
		t.Fatalf("status = %q, want %q", resumed.Final.Status, StatusRejected)
	}
	if resumed.Final.ActionExecuted {
		t.Fatalf("ActionExecuted = true, want false")
	}
	if !strings.Contains(resumed.Final.Summary, "rollback window is closed") {
		t.Fatalf("summary = %q, want rejection reason", resumed.Final.Summary)
	}
}

func TestServiceBypassesApprovalForLowRiskSignal(t *testing.T) {
	ctx := context.Background()
	service := NewService()

	result, err := service.Start(ctx, IncidentInput{
		Symptom:     "staging warning log spike",
		Service:     "checkout",
		Environment: "staging",
	}, "low-risk")
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	if result.NeedsApproval {
		t.Fatalf("NeedsApproval = true, want false")
	}
	if result.PendingApproval != nil {
		t.Fatalf("PendingApproval = %#v, want nil", result.PendingApproval)
	}
	if result.Final == nil {
		t.Fatalf("Final is nil")
	}
	if result.Final.Status != StatusAutoCompleted {
		t.Fatalf("status = %q, want %q", result.Final.Status, StatusAutoCompleted)
	}
}
