package graphtool

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/cloudwego/eino/compose"
)

type echoInput struct {
	Message string `json:"message" jsonschema:"description=Message to echo,required"`
}

type echoOutput struct {
	Result string `json:"result"`
}

func TestInvokableGraphToolRunsCompiledGraphWithJSONArguments(t *testing.T) {
	ctx := context.Background()
	chain := compose.NewChain[*echoInput, *echoOutput]()
	chain.AppendLambda(compose.InvokableLambda(func(_ context.Context, input *echoInput) (*echoOutput, error) {
		return &echoOutput{Result: "graph saw: " + input.Message}, nil
	}))

	tool, err := NewInvokableGraphTool[*echoInput, *echoOutput](
		chain,
		"echo_graph",
		"Echoes input through a compiled graph.",
	)
	if err != nil {
		t.Fatalf("NewInvokableGraphTool returned error: %v", err)
	}

	info, err := tool.Info(ctx)
	if err != nil {
		t.Fatalf("Info returned error: %v", err)
	}
	if info.Name != "echo_graph" {
		t.Fatalf("tool name = %q, want echo_graph", info.Name)
	}

	outputJSON, err := tool.InvokableRun(ctx, `{"message":"hello"}`)
	if err != nil {
		t.Fatalf("InvokableRun returned error: %v", err)
	}

	var output echoOutput
	if err := json.Unmarshal([]byte(outputJSON), &output); err != nil {
		t.Fatalf("output JSON = %q, unmarshal error: %v", outputJSON, err)
	}
	if output.Result != "graph saw: hello" {
		t.Fatalf("output result = %q, want graph result", output.Result)
	}
}

func TestInvokableGraphToolRejectsInvalidJSONArguments(t *testing.T) {
	ctx := context.Background()
	chain := compose.NewChain[*echoInput, *echoOutput]()
	chain.AppendLambda(compose.InvokableLambda(func(_ context.Context, input *echoInput) (*echoOutput, error) {
		return &echoOutput{Result: input.Message}, nil
	}))
	tool, err := NewInvokableGraphTool[*echoInput, *echoOutput](chain, "echo_graph", "Echoes input.")
	if err != nil {
		t.Fatalf("NewInvokableGraphTool returned error: %v", err)
	}

	_, err = tool.InvokableRun(ctx, `{not-json`)
	if err == nil {
		t.Fatal("InvokableRun returned nil error for invalid JSON")
	}
	if !strings.Contains(err.Error(), "decode graph tool input") {
		t.Fatalf("error = %v, want decode context", err)
	}
}

func TestNewInvokableGraphToolRequiresCompilable(t *testing.T) {
	_, err := NewInvokableGraphTool[*echoInput, *echoOutput](nil, "echo_graph", "Echoes input.")
	if !errors.Is(err, ErrCompilableRequired) {
		t.Fatalf("error = %v, want %v", err, ErrCompilableRequired)
	}
}
