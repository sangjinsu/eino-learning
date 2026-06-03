package humanloop

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"

	StatusApproved      = "approved"
	StatusRejected      = "rejected"
	StatusAutoCompleted = "auto-completed"
)

var (
	ErrApprovalDecisionRequired = errors.New("human loop: approval decision is required")
	ErrIncidentSymptomRequired  = errors.New("human loop: incident symptom is required")
)

type IncidentInput struct {
	Symptom     string
	Service     string
	Environment string
}

type ApprovalRequest struct {
	Service        string
	Environment    string
	Severity       string
	ProposedAction string
	Reason         string
}

type ApprovalDecision struct {
	Approved bool
	Reviewer string
	Reason   string
}

type ApprovalResult struct {
	Status         string
	Service        string
	Environment    string
	Severity       string
	Reviewer       string
	ActionExecuted bool
	Summary        string
}

type RunResult struct {
	NeedsApproval   bool
	InterruptID     string
	PendingApproval *ApprovalRequest
	Final           *ApprovalResult
}

type Service struct {
	store compose.CheckPointStore
}

type approvalState struct {
	Symptom        string
	Service        string
	Environment    string
	Severity       string
	Reason         string
	ProposedAction string
}

type inMemoryCheckPointStore struct {
	mu   sync.Mutex
	data map[string][]byte
}

var registerOnce sync.Once

func NewService() *Service {
	registerSerializableTypes()

	return &Service{
		store: &inMemoryCheckPointStore{
			data: make(map[string][]byte),
		},
	}
}

func (s *Service) Start(ctx context.Context, input IncidentInput, checkpointID string) (*RunResult, error) {
	runnable, err := compileApprovalGraph(ctx, s.store)
	if err != nil {
		return nil, err
	}

	result, err := runnable.Invoke(ctx, &input, compose.WithCheckPointID(checkpointID))
	if err == nil {
		return &RunResult{Final: result}, nil
	}

	interruptInfo, ok := compose.ExtractInterruptInfo(err)
	if !ok {
		return nil, err
	}
	if len(interruptInfo.InterruptContexts) == 0 {
		return nil, fmt.Errorf("human loop: interrupt has no contexts")
	}

	interrupt := interruptInfo.InterruptContexts[0]
	request, ok := interrupt.Info.(*ApprovalRequest)
	if !ok {
		return nil, fmt.Errorf("human loop: unexpected interrupt info %T", interrupt.Info)
	}

	return &RunResult{
		NeedsApproval:   true,
		InterruptID:     interrupt.ID,
		PendingApproval: request,
	}, nil
}

func (s *Service) Resume(ctx context.Context, checkpointID string, interruptID string, decision ApprovalDecision) (*RunResult, error) {
	runnable, err := compileApprovalGraph(ctx, s.store)
	if err != nil {
		return nil, err
	}

	resumeCtx := compose.ResumeWithData(ctx, interruptID, decision)
	result, err := runnable.Invoke(resumeCtx, &IncidentInput{}, compose.WithCheckPointID(checkpointID))
	if err != nil {
		return nil, err
	}

	return &RunResult{Final: result}, nil
}

func compileApprovalGraph(ctx context.Context, store compose.CheckPointStore) (compose.Runnable[*IncidentInput, *ApprovalResult], error) {
	graph := compose.NewGraph[*IncidentInput, *ApprovalResult]()

	if err := graph.AddLambdaNode("triage", compose.InvokableLambda(triageIncident)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("approval", compose.InvokableLambda(waitForApproval)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("format_result", compose.InvokableLambda(formatApprovalResult)); err != nil {
		return nil, err
	}

	for _, edge := range [][2]string{
		{compose.START, "triage"},
		{"triage", "approval"},
		{"approval", "format_result"},
		{"format_result", compose.END},
	} {
		if err := graph.AddEdge(edge[0], edge[1]); err != nil {
			return nil, err
		}
	}

	return graph.Compile(ctx, compose.WithCheckPointStore(store), compose.WithGraphName("humanloop"))
}

func triageIncident(_ context.Context, input *IncidentInput) (*approvalState, error) {
	if input == nil || strings.TrimSpace(input.Symptom) == "" {
		return nil, ErrIncidentSymptomRequired
	}

	service := strings.TrimSpace(input.Service)
	if service == "" {
		service = "unknown-service"
	}

	environment := strings.TrimSpace(input.Environment)
	if environment == "" {
		environment = "unknown-env"
	}

	state := &approvalState{
		Symptom:     strings.TrimSpace(input.Symptom),
		Service:     service,
		Environment: environment,
	}

	classify(state)
	state.ProposedAction = proposeAction(state)
	return state, nil
}

func waitForApproval(ctx context.Context, state *approvalState) (*approvalState, error) {
	wasInterrupted, hasState, saved := compose.GetInterruptState[approvalState](ctx)
	if wasInterrupted && hasState {
		state = &saved
		isResumeTarget, hasData, decision := compose.GetResumeContext[ApprovalDecision](ctx)
		if !isResumeTarget {
			return nil, compose.StatefulInterrupt(ctx, approvalRequest(state), *state)
		}
		if !hasData {
			return nil, ErrApprovalDecisionRequired
		}
		applyDecision(state, decision)
		return state, nil
	}

	if state == nil {
		return nil, ErrIncidentSymptomRequired
	}

	if requiresApproval(state.Severity) {
		return nil, compose.StatefulInterrupt(ctx, approvalRequest(state), *state)
	}

	state.Reason = "low-risk signal can be handled without manual approval"
	return state, nil
}

func formatApprovalResult(_ context.Context, state *approvalState) (*ApprovalResult, error) {
	switch state.Reason {
	case "":
		state.Reason = "no manual approval required"
	}

	status := StatusAutoCompleted
	actionExecuted := false
	reviewer := ""

	if strings.HasPrefix(state.Reason, "approved by ") {
		status = StatusApproved
		actionExecuted = true
		reviewer = strings.TrimPrefix(strings.Split(state.Reason, ":")[0], "approved by ")
	}
	if strings.HasPrefix(state.Reason, "rejected by ") {
		status = StatusRejected
		reviewer = strings.TrimPrefix(strings.Split(state.Reason, ":")[0], "rejected by ")
	}

	return &ApprovalResult{
		Status:         status,
		Service:        state.Service,
		Environment:    state.Environment,
		Severity:       state.Severity,
		Reviewer:       reviewer,
		ActionExecuted: actionExecuted,
		Summary:        fmt.Sprintf("%s/%s %s: %s", state.Service, state.Environment, state.Severity, state.Reason),
	}, nil
}

func classify(state *approvalState) {
	text := strings.ToLower(strings.Join([]string{state.Symptom, state.Environment}, " "))
	state.Severity = SeverityLow

	if containsAny(text, "prod", "production") && containsAny(text, "500", "error", "outage", "down", "unavailable") {
		state.Severity = SeverityCritical
		state.Reason = "production customer-impacting failure signal"
		return
	}
	if containsAny(text, "prod", "production") || containsAny(text, "page", "paging", "latency", "timeout") {
		state.Severity = SeverityHigh
		state.Reason = "urgent production or paging signal"
		return
	}
	if containsAny(text, "staging", "warning", "warn", "log spike", "degraded") {
		state.Severity = SeverityLow
		state.Reason = "non-production or warning-only signal"
		return
	}

	state.Severity = SeverityMedium
	state.Reason = "unclear impact requires human triage"
}

func proposeAction(state *approvalState) string {
	if state.Severity == SeverityCritical {
		return fmt.Sprintf("Check the latest %s deployment and rollback plan.", state.Service)
	}
	if state.Severity == SeverityHigh {
		return "Notify the service owner and prepare mitigation notes."
	}
	return "Capture the finding in the incident notes and keep monitoring."
}

func approvalRequest(state *approvalState) *ApprovalRequest {
	return &ApprovalRequest{
		Service:        state.Service,
		Environment:    state.Environment,
		Severity:       state.Severity,
		ProposedAction: state.ProposedAction,
		Reason:         state.Reason,
	}
}

func applyDecision(state *approvalState, decision ApprovalDecision) {
	reviewer := strings.TrimSpace(decision.Reviewer)
	if reviewer == "" {
		reviewer = "unknown-reviewer"
	}

	reason := strings.TrimSpace(decision.Reason)
	if reason == "" {
		reason = "no reason provided"
	}

	if decision.Approved {
		state.Reason = fmt.Sprintf("approved by %s: %s; executing %s", reviewer, reason, state.ProposedAction)
		return
	}

	state.Reason = fmt.Sprintf("rejected by %s: %s; skipped %s", reviewer, reason, state.ProposedAction)
}

func requiresApproval(severity string) bool {
	return severity == SeverityCritical || severity == SeverityHigh
}

func containsAny(text string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(text, candidate) {
			return true
		}
	}
	return false
}

func registerSerializableTypes() {
	registerOnce.Do(func() {
		schema.RegisterName[approvalState]("humanloop_approval_state")
		schema.RegisterName[*ApprovalRequest]("humanloop_approval_request")
	})
}

func (s *inMemoryCheckPointStore) Get(_ context.Context, checkPointID string) ([]byte, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, ok := s.data[checkPointID]
	if !ok {
		return nil, false, nil
	}

	return append([]byte(nil), data...), true, nil
}

func (s *inMemoryCheckPointStore) Set(_ context.Context, checkPointID string, checkPoint []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[checkPointID] = append([]byte(nil), checkPoint...)
	return nil
}
