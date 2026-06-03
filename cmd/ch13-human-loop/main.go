package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/sangjinsu/eino-learning/internal/llm/humanloop"
)

const (
	defaultCheckpointID = "chapter13-demo"
	defaultSymptom      = "checkout 500 errors increased after deploy"
	defaultService      = "checkout"
	defaultEnvironment  = "prod"
)

func main() {
	decision := humanloop.ApprovalDecision{
		Approved: true,
		Reviewer: "sre-oncall",
		Reason:   "customer impact confirmed",
	}
	if len(os.Args) > 1 && strings.EqualFold(os.Args[1], "reject") {
		decision = humanloop.ApprovalDecision{
			Approved: false,
			Reviewer: "incident-commander",
			Reason:   "rollback window is closed",
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := run(ctx, decision)
	if err != nil {
		log.Fatal(err)
	}

	printResult(os.Stdout, result)
}

func run(ctx context.Context, decision humanloop.ApprovalDecision) (*humanloop.RunResult, error) {
	service := humanloop.NewService()
	start, err := service.Start(ctx, humanloop.IncidentInput{
		Symptom:     defaultSymptom,
		Service:     defaultService,
		Environment: defaultEnvironment,
	}, defaultCheckpointID)
	if err != nil {
		return nil, err
	}
	if !start.NeedsApproval {
		return start, nil
	}

	resumed, err := service.Resume(ctx, defaultCheckpointID, start.InterruptID, decision)
	if err != nil {
		return nil, err
	}

	resumed.NeedsApproval = true
	resumed.InterruptID = start.InterruptID
	resumed.PendingApproval = start.PendingApproval
	return resumed, nil
}

func printResult(w io.Writer, result *humanloop.RunResult) {
	fmt.Fprintln(w, "human-in-the-loop:")
	fmt.Fprintln(w, "incident -> triage -> approval interrupt -> reviewer decision -> final result")

	if result.PendingApproval != nil {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "approval request:")
		fmt.Fprintf(w, "interrupt id: %s\n", result.InterruptID)
		fmt.Fprintf(w, "service: %s\n", result.PendingApproval.Service)
		fmt.Fprintf(w, "environment: %s\n", result.PendingApproval.Environment)
		fmt.Fprintf(w, "severity: %s\n", result.PendingApproval.Severity)
		fmt.Fprintf(w, "reason: %s\n", result.PendingApproval.Reason)
		fmt.Fprintf(w, "proposed action: %s\n", result.PendingApproval.ProposedAction)
	}

	if result.Final == nil {
		return
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "final result:")
	fmt.Fprintf(w, "status: %s\n", result.Final.Status)
	fmt.Fprintf(w, "reviewer: %s\n", result.Final.Reviewer)
	fmt.Fprintf(w, "action executed: %t\n", result.Final.ActionExecuted)
	fmt.Fprintf(w, "summary: %s\n", result.Final.Summary)
}
