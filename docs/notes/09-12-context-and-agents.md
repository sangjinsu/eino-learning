# Notes 09-12: Context And Agents

## Chapter 09

- RAG는 model이 바로 답하지 않고 먼저 관련 문서를 검색한 뒤, 검색 context를 prompt에 넣어 답변하는 구조입니다.
- 이번 장은 `testdata/docs/ch09-rag`의 Markdown/Text 문서만 사용합니다.
- CLI는 문서의 첫 non-empty line을 title로, 파일 경로를 source metadata로 저장합니다.
- 출력은 retrieved sources, prompt context summary, final answer 순서로 구성해 답변이 어떤 문서에 근거했는지 먼저 확인하게 합니다.
- v1은 in-memory keyword retriever만 사용합니다. PDF parser, embedding provider, vector store는 의도적으로 제외합니다.
- `OPENAI_API_KEY`가 없으면 기존 model-backed CLI처럼 설정 안내 후 종료합니다.
- Unit test는 외부 API 없이 CLI formatting과 RAG service를 검증하고, 실제 OpenAI 호출은 `RUN_EINO_INTEGRATION=1`일 때만 실행합니다.
- 실행 예시는 `go run ./cmd/ch09-rag 'RAG는 검색된 문서를 어떻게 답변 근거로 사용하나요?'`이며, OpenAI ChatModel 기반 RAG라 `OPENAI_API_KEY`가 필요합니다.
- API key 없이 흐름을 확인할 때는 `go test ./cmd/ch09-rag ./internal/llm/rag -count=1`을 사용합니다.
- 출력은 `retrieved sources`를 먼저 보여주므로 final answer를 읽기 전에 어떤 문서가 근거로 들어갔는지 확인할 수 있습니다.

```mermaid
flowchart TD
    question["질문"] --> retriever["Retriever<br/>keyword overlap"]
    corpus["Markdown/Text corpus"] --> retriever
    retriever --> docs["관련 문서<br/>score + source"]
    docs --> context["context block"]
    question --> template["RAG ChatTemplate"]
    context --> template
    template --> messages["prompt messages"]
    messages --> model["ChatModel"]
    model --> answer["answer + sources"]
```

이 그래프에서 `Retriever`는 답변을 생성하지 않습니다. 검색된 문서를 `context block`으로 바꾸고, `ChatTemplate`이 질문과 context를 함께 model 입력으로 만드는 것이 Chapter 09의 핵심입니다.

## Chapter 10

- MCP는 LLM host/client가 server의 tools, resources, prompts를 표준 protocol로 발견하고 호출하게 해 줍니다.
- 이번 장의 server는 local stdio transport를 사용하므로 일반 CLI 출력 프로그램이 아니라 MCP client가 stdin/stdout으로 연결하는 process입니다.
- `mcp.AddTool`은 typed Go handler를 받아 input schema와 structured output을 자동으로 구성합니다.
- 기존 `tools.Calculate`를 재사용하지만, MCP SDK의 JSON schema 추론과 충돌하지 않도록 MCP 전용 input type을 얇게 둡니다.
- `server.AddResource`는 `eino-learning://chapters/mcp` URI의 읽기 전용 학습 context를 제공합니다.
- `cmd/ch10-mcp-client`는 `mcp.CommandTransport`로 `cmd/ch10-mcp-server`를 subprocess로 실행해 tool call과 resource read를 눈으로 확인하는 예시입니다.
- Unit test는 `mcp.NewInMemoryTransports`로 실제 stdio 없이 MCP client/server session을 검증합니다.

```mermaid
flowchart LR
    mcpClient["MCP Client"] --> mcpServer["MCP Server"]
    mcpServer --> calculatorTool["Calculator tool"]
    mcpServer --> chapterResource["Chapter resource"]
    calculatorTool --> calculatorLogic["tools Calculate"]
    chapterResource --> summaryText["MCP summary text"]
```

## Chapter 11

- ReAct Agent는 model이 tool call을 요청하면 tool을 실행하고, 그 tool result를 다시 model 입력에 넣는 loop를 agent가 대신 관리하는 구조입니다.
- 이번 장은 `github.com/cloudwego/eino/flow/agent/react`의 `react.NewAgent`를 사용합니다.
- `react.AgentConfig`의 핵심 입력은 tool call이 가능한 `ToolCallingModel`, 실제 tool 구현을 담은 `ToolsConfig`, loop 상한인 `MaxStep`입니다.
- Chapter 04에서는 first `Generate`, `ToolsNode`, second `Generate`를 service가 직접 연결했습니다. Chapter 11에서는 같은 calculator tool을 ReAct Agent에 등록해 반복 흐름을 agent 내부 graph에 맡깁니다.
- `MaxStep`은 agent가 무한히 tool call을 반복하지 않도록 막는 안전장치입니다. 이 저장소의 기본값은 Eino ReAct Agent의 기본 의도에 맞춰 `12`로 둡니다.
- 실행 예시는 `go run ./cmd/ch11-react-agent '12 * (3 + 4)를 계산하고 풀이를 설명해 주세요'`이며, OpenAI ChatModel 기반 ReAct Agent라 `OPENAI_API_KEY`가 필요합니다.
- API key 없이 흐름을 확인할 때는 `go test ./cmd/ch11-react-agent ./internal/llm/agent -count=1`을 사용합니다.
- 출력의 `available tools`와 `max step`을 먼저 확인한 뒤, final answer가 calculator tool을 사용한 결과를 반영하는지 봅니다.

```mermaid
flowchart TD
    question["질문"] --> agent["ReAct Agent"]
    agent --> model1["ChatModel"]
    model1 --> toolCall["ToolCall: calculator"]
    toolCall --> toolsNode["ToolsNode"]
    toolsNode --> toolMessage["ToolMessage: 계산 결과"]
    toolMessage --> model2["ChatModel"]
    model2 --> answer["final answer"]
    maxStep["MaxStep"] -. "loop 상한" .-> agent
```

이 그래프에서 애플리케이션 코드는 `ChatModel -> ToolsNode -> ChatModel`을 직접 반복하지 않습니다. tool schema 등록, tool 실행, 다음 model 호출을 ReAct Agent가 graph로 관리하는 것이 Chapter 11의 핵심입니다.

## Chapter 12

- GraphTool은 Graph, Chain, Workflow처럼 compile 가능한 Eino composition을 agent가 호출할 수 있는 tool로 감싸는 adapter입니다.
- 이번 장은 외부 예제 repository를 dependency로 추가하지 않고, 현재 Eino version 위에서 학습용 `internal/graphtool.NewInvokableGraphTool`을 직접 둡니다.
- adapter는 tool argument JSON을 typed graph input으로 decode하고, compiled `Runnable.Invoke` 결과를 JSON string으로 encode합니다.
- `devops_triage` tool은 `compose.Graph`로 만든 deterministic DevOps triage workflow를 감싼 예시입니다.
- graph는 `normalize -> classify -> recommend -> format_output` 순서로 symptom, service, environment를 severity, summary, next actions로 바꿉니다.
- 실행 예시는 `go run ./cmd/ch12-graphtool 'checkout prod에서 500 errors가 배포 이후 증가했습니다'`이며, OpenAI ChatModel 기반 ReAct Agent라 `OPENAI_API_KEY`가 필요합니다.
- API key 없이 흐름을 확인할 때는 `go test ./internal/graphtool ./internal/llm/graphtool ./cmd/ch12-graphtool -count=1`을 사용합니다.
- 출력의 `registered tools`와 `graph tool input shape`를 먼저 확인한 뒤, final answer가 `devops_triage` 결과를 반영하는지 봅니다.

```mermaid
flowchart TD
    question["질문"] --> agent["ReAct Agent"]
    agent --> model1["ChatModel"]
    model1 --> toolCall["ToolCall: devops_triage"]
    toolCall --> graphTool["GraphTool adapter"]
    graphTool --> normalize["normalize"]
    normalize --> classify["classify severity"]
    classify --> recommend["recommend actions"]
    recommend --> output["JSON tool result"]
    output --> model2["ChatModel"]
    model2 --> answer["final answer"]
```

이 그래프에서 agent는 graph 내부 node를 직접 알지 못합니다. agent에게는 `devops_triage`라는 tool schema만 보이고, 운영 triage 절차는 Graph 안에서 deterministic하게 실행되는 것이 Chapter 12의 핵심입니다.
