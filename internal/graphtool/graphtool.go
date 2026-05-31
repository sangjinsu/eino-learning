package graphtool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

var ErrCompilableRequired = errors.New("graph tool: compilable graph is required")

type Compilable[I, O any] interface {
	Compile(ctx context.Context, opts ...compose.GraphCompileOption) (compose.Runnable[I, O], error)
}

type InvokableGraphTool[I, O any] struct {
	compilable     Compilable[I, O]
	compileOptions []compose.GraphCompileOption
	info           *schema.ToolInfo
}

func NewInvokableGraphTool[I, O any](
	compilable Compilable[I, O],
	name string,
	description string,
	opts ...compose.GraphCompileOption,
) (einotool.InvokableTool, error) {
	if compilable == nil {
		return nil, ErrCompilableRequired
	}

	info, err := utils.GoStruct2ToolInfo[I](name, description)
	if err != nil {
		return nil, fmt.Errorf("build graph tool info: %w", err)
	}

	return &InvokableGraphTool[I, O]{
		compilable:     compilable,
		compileOptions: append([]compose.GraphCompileOption(nil), opts...),
		info:           info,
	}, nil
}

func (g *InvokableGraphTool[I, O]) Info(_ context.Context) (*schema.ToolInfo, error) {
	return g.info, nil
}

func (g *InvokableGraphTool[I, O]) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...einotool.Option) (string, error) {
	_ = opts

	var input I
	if err := json.Unmarshal([]byte(argumentsInJSON), &input); err != nil {
		return "", fmt.Errorf("decode graph tool input: %w", err)
	}

	runnable, err := g.compilable.Compile(ctx, g.compileOptions...)
	if err != nil {
		return "", fmt.Errorf("compile graph tool: %w", err)
	}

	output, err := runnable.Invoke(ctx, input)
	if err != nil {
		return "", fmt.Errorf("invoke graph tool: %w", err)
	}

	outputJSON, err := json.Marshal(output)
	if err != nil {
		return "", fmt.Errorf("encode graph tool output: %w", err)
	}

	return string(outputJSON), nil
}
