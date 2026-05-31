package graphtool

import (
	"context"
	"errors"
	"fmt"
	"strings"

	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	graphadapter "github.com/sangjinsu/eino-learning/internal/graphtool"
)

const (
	TriageToolName = "devops_triage"

	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"
)

var ErrSymptomRequired = errors.New("devops triage graph: symptom is required")

type TriageInput struct {
	Symptom     string `json:"symptom" jsonschema:"description=Observed incident symptom or alert text,required"`
	Service     string `json:"service" jsonschema:"description=Service name related to the symptom"`
	Environment string `json:"environment" jsonschema:"description=Environment such as prod staging or dev"`
}

type TriageOutput struct {
	Service     string   `json:"service"`
	Environment string   `json:"environment"`
	Severity    string   `json:"severity"`
	Summary     string   `json:"summary"`
	NextActions []string `json:"next_actions"`
}

type triageState struct {
	Symptom     string
	Service     string
	Environment string
	Severity    string
	Reasons     []string
	NextActions []string
}

func NewTriageGraphTool(ctx context.Context) (einotool.InvokableTool, error) {
	graph, err := NewTriageGraph(ctx)
	if err != nil {
		return nil, err
	}

	return graphadapter.NewInvokableGraphTool[*TriageInput, *TriageOutput](
		graph,
		TriageToolName,
		"Classify a DevOps incident symptom and return severity, summary, and next actions.",
	)
}

func NewTriageGraph(_ context.Context) (*compose.Graph[*TriageInput, *TriageOutput], error) {
	graph := compose.NewGraph[*TriageInput, *TriageOutput]()

	if err := graph.AddLambdaNode("normalize", compose.InvokableLambda(normalizeInput)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("classify", compose.InvokableLambda(classifySeverity)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("recommend", compose.InvokableLambda(recommendActions)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("format_output", compose.InvokableLambda(formatOutput)); err != nil {
		return nil, err
	}

	for _, edge := range [][2]string{
		{compose.START, "normalize"},
		{"normalize", "classify"},
		{"classify", "recommend"},
		{"recommend", "format_output"},
		{"format_output", compose.END},
	} {
		if err := graph.AddEdge(edge[0], edge[1]); err != nil {
			return nil, err
		}
	}

	return graph, nil
}

func normalizeInput(_ context.Context, input *TriageInput) (*triageState, error) {
	if input == nil || strings.TrimSpace(input.Symptom) == "" {
		return nil, ErrSymptomRequired
	}

	service := strings.TrimSpace(input.Service)
	if service == "" {
		service = "unknown-service"
	}

	environment := strings.TrimSpace(input.Environment)
	if environment == "" {
		environment = "unknown-env"
	}

	return &triageState{
		Symptom:     strings.TrimSpace(input.Symptom),
		Service:     service,
		Environment: environment,
	}, nil
}

func classifySeverity(_ context.Context, state *triageState) (*triageState, error) {
	text := strings.ToLower(strings.Join([]string{state.Symptom, state.Environment}, " "))
	state.Severity = SeverityLow

	if containsAny(text, "prod", "production") && containsAny(text, "500", "error", "outage", "down", "unavailable") {
		state.Severity = SeverityCritical
		state.Reasons = append(state.Reasons, "production customer-impacting failure signal")
		return state, nil
	}
	if containsAny(text, "prod", "production") || containsAny(text, "page", "paging", "latency", "timeout") {
		state.Severity = SeverityHigh
		state.Reasons = append(state.Reasons, "urgent production or paging signal")
		return state, nil
	}
	if containsAny(text, "staging", "warning", "warn", "log spike", "degraded") {
		state.Severity = SeverityLow
		state.Reasons = append(state.Reasons, "non-production or warning-only signal")
		return state, nil
	}

	state.Severity = SeverityMedium
	state.Reasons = append(state.Reasons, "unclear impact requires human triage")
	return state, nil
}

func recommendActions(_ context.Context, state *triageState) (*triageState, error) {
	state.NextActions = []string{
		fmt.Sprintf("Open the %s service dashboard for %s.", state.Service, state.Environment),
		"Compare error rate, latency, and traffic against the previous baseline.",
	}

	if state.Severity == SeverityCritical {
		state.NextActions = append(state.NextActions, fmt.Sprintf("Check the latest %s deployment and rollback plan.", state.Service))
		state.NextActions = append(state.NextActions, "Page the on-call owner if customer impact is confirmed.")
		return state, nil
	}

	if state.Severity == SeverityHigh {
		state.NextActions = append(state.NextActions, "Notify the service owner and prepare mitigation notes.")
		return state, nil
	}

	state.NextActions = append(state.NextActions, "Capture the finding in the incident notes and keep monitoring.")
	return state, nil
}

func formatOutput(_ context.Context, state *triageState) (*TriageOutput, error) {
	return &TriageOutput{
		Service:     state.Service,
		Environment: state.Environment,
		Severity:    state.Severity,
		Summary:     fmt.Sprintf("%s in %s is %s: %s", state.Service, state.Environment, state.Severity, state.Symptom),
		NextActions: append([]string(nil), state.NextActions...),
	}, nil
}

func containsAny(text string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(text, candidate) {
			return true
		}
	}
	return false
}
