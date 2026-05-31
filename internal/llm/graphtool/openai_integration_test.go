package graphtool

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/model"
	einotool "github.com/cloudwego/eino/components/tool"
	reactagent "github.com/sangjinsu/eino-learning/internal/llm/agent"
	llmopenai "github.com/sangjinsu/eino-learning/internal/llm/openai"
)

func TestOpenAIGraphToolAgentIntegration(t *testing.T) {
	if !llmopenai.IntegrationEnabled() {
		t.Skip("set RUN_EINO_INTEGRATION=1 to run OpenAI GraphTool integration test")
	}

	cfg := llmopenai.LoadConfigFromEnv()
	if strings.TrimSpace(cfg.APIKey) == "" {
		t.Skip("set OPENAI_API_KEY to run OpenAI GraphTool integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	chatModel, err := llmopenai.NewChatModel(ctx, cfg)
	if err != nil {
		t.Fatalf("NewChatModel returned error: %v", err)
	}
	toolCallingModel, ok := chatModel.(model.ToolCallingChatModel)
	if !ok {
		t.Fatal("OpenAI chat model does not support tool calling")
	}
	triageTool, err := NewTriageGraphTool(ctx)
	if err != nil {
		t.Fatalf("NewTriageGraphTool returned error: %v", err)
	}

	service := reactagent.NewService(toolCallingModel, []einotool.BaseTool{triageTool})
	result, err := service.Ask(ctx, "Use devops_triage to triage checkout prod 500 errors after deploy. Answer in one short sentence.")
	if err != nil {
		t.Fatalf("Ask returned error: %v", err)
	}
	if strings.TrimSpace(result.Answer()) == "" {
		t.Fatal("final answer is blank")
	}
	if len(result.AvailableTools) != 1 || result.AvailableTools[0] != TriageToolName {
		t.Fatalf("available tools = %#v, want %s", result.AvailableTools, TriageToolName)
	}
}
