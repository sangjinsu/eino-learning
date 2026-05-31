package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	einotool "github.com/cloudwego/eino/components/tool"
	reactagent "github.com/sangjinsu/eino-learning/internal/llm/agent"
	llmgraphtool "github.com/sangjinsu/eino-learning/internal/llm/graphtool"
	llmopenai "github.com/sangjinsu/eino-learning/internal/llm/openai"
)

const (
	defaultQuestion = "devops_triage tool을 사용해 checkout prod에서 500 errors가 배포 이후 증가한 상황의 severity와 next action을 정리해 주세요."
	toolInputShape  = `{"symptom":"checkout 500 errors increased after deploy","service":"checkout","environment":"prod"}`
)

type cliResult struct {
	Question       string
	AvailableTools []string
	ToolInputShape string
	FinalAnswer    string
}

func main() {
	question := defaultQuestion
	if len(os.Args) > 1 {
		question = strings.Join(os.Args[1:], " ")
	}

	cfg := llmopenai.LoadConfigFromEnv()
	if err := cfg.Validate(); err != nil {
		fmt.Println("OpenAI API key is not configured.")
		fmt.Println("Set OPENAI_API_KEY in your shell or .env to run model-backed GraphTool agent.")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	result, err := run(ctx, cfg, question)
	if err != nil {
		log.Fatal(err)
	}

	printResult(os.Stdout, result)
}

func run(ctx context.Context, cfg llmopenai.Config, question string) (*cliResult, error) {
	chatModel, err := llmopenai.NewChatModel(ctx, cfg)
	if err != nil {
		return nil, err
	}

	toolCallingModel, ok := chatModel.(model.ToolCallingChatModel)
	if !ok {
		return nil, fmt.Errorf("OpenAI chat model does not support tool calling")
	}

	triageTool, err := llmgraphtool.NewTriageGraphTool(ctx)
	if err != nil {
		return nil, err
	}

	tools := []einotool.BaseTool{triageTool}
	service := reactagent.NewService(toolCallingModel, tools)
	answer, err := service.Ask(ctx, question)
	if err != nil {
		return nil, err
	}

	return &cliResult{
		Question:       question,
		AvailableTools: answer.AvailableTools,
		ToolInputShape: toolInputShape,
		FinalAnswer:    answer.Answer(),
	}, nil
}

func printResult(w io.Writer, result *cliResult) {
	fmt.Fprintln(w, "graph tool agent:")
	fmt.Fprintln(w, "question -> ReAct Agent -> devops_triage GraphTool -> triage graph -> final answer")

	fmt.Fprintln(w)
	fmt.Fprintln(w, "question:")
	fmt.Fprintln(w, result.Question)

	fmt.Fprintln(w)
	fmt.Fprintln(w, "registered tools:")
	if len(result.AvailableTools) == 0 {
		fmt.Fprintln(w, "- none")
	}
	for _, name := range result.AvailableTools {
		fmt.Fprintf(w, "- %s\n", name)
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "graph tool input shape:")
	fmt.Fprintln(w, result.ToolInputShape)

	fmt.Fprintln(w)
	fmt.Fprintln(w, "final answer:")
	fmt.Fprintln(w, result.FinalAnswer)
}
