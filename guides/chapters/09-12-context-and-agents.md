# Chapters 09-12: Context And Agents

## Chapter 09. RAG 기초

목표:

- Eino `Retriever`가 자연어 질문으로 관련 `schema.Document`를 검색하는 방식을 이해합니다.
- Markdown/Text 예시 문서를 in-memory keyword retriever로 검색합니다.
- 검색 context를 prompt에 삽입해 ChatModel이 source-grounded answer를 만들게 합니다.
- CLI에서 retrieved sources, prompt context summary, final answer를 순서대로 확인합니다.

완료 기준:

- `internal/llm/rag`에 RAG service와 in-memory keyword retriever가 있습니다.
- `cmd/ch09-rag` 예제가 `OPENAI_API_KEY`를 읽어 실제 OpenAI ChatModel 기반 RAG를 실행합니다.
- CLI 기본 질문은 한국어 예시로 구성합니다.
- 예시 문서는 `testdata/docs/ch09-rag`의 Markdown/Text 파일만 사용합니다.
- `docs/notes/09-12-context-and-agents.md`에 `question -> Retriever -> context -> ChatTemplate -> ChatModel -> answer + sources` 흐름 그래프가 있습니다.
- PDF parser, embedding provider, vector store는 v1 범위에서 제외합니다.
- Integration test는 `RUN_EINO_INTEGRATION=1`에서만 실제 OpenAI API를 호출합니다.
- `go test ./...`가 통과합니다.

## Chapter 10. MCP 기초

목표:

- MCP server가 tools와 resources를 표준 protocol로 노출하는 흐름을 이해합니다.
- local stdio transport로 실행되는 학습용 MCP server를 만듭니다.
- 기존 safe calculator를 MCP tool로 재사용합니다.
- 읽기 전용 chapter resource를 제공해 context 노출 방식을 확인합니다.

완료 기준:

- `internal/mcpdemo`에 MCP server factory가 있습니다.
- `calculator` MCP tool은 `internal/tools.Calculate`를 재사용합니다.
- `eino-learning://chapters/mcp` resource가 MCP 개념 요약 text를 반환합니다.
- `cmd/ch10-mcp-server` 예제가 stdio MCP server를 실행합니다.
- `cmd/ch10-mcp-client` 예제가 server를 띄워 tool call과 resource read 결과를 출력합니다.
- Unit test는 in-memory transport로 tool call과 resource read를 검증합니다.
- `go test ./...`가 통과합니다.

## Chapter 11. ReAct Agent

목표:

- Eino ReAct Agent가 `ChatModel -> ToolsNode -> ChatModel` loop를 자동으로 실행하는 방식을 이해합니다.
- `react.NewAgent`와 `react.AgentConfig`의 핵심 입력인 `ToolCallingModel`, `ToolsConfig`, `MaxStep`을 확인합니다.
- Chapter 04의 safe calculator tool을 재사용해 manual tool-calling loop와 agent loop의 차이를 비교합니다.
- CLI에서 등록된 tool, 최대 step, final answer를 순서대로 확인합니다.

완료 기준:

- `internal/llm/agent`에 ReAct Agent service가 있습니다.
- service는 `model.ToolCallingChatModel`과 `[]tool.BaseTool`을 받아 `react.NewAgent`를 구성합니다.
- 기본 `MaxStep`은 학습용 상수로 노출하고, option으로 조정할 수 있습니다.
- `cmd/ch11-react-agent` 예제가 `OPENAI_API_KEY`를 읽어 실제 OpenAI ChatModel 기반 ReAct Agent를 실행합니다.
- CLI 기본 질문은 한국어 calculator 예시로 구성합니다.
- Unit test는 fake tool-calling model로 tool call, tool message, final answer loop를 검증합니다.
- Integration test는 `RUN_EINO_INTEGRATION=1`에서만 실제 OpenAI API를 호출합니다.
- `go test ./...`가 통과합니다.

## Chapter 12. GraphTool

목표:

- `compose.Graph`로 만든 deterministic workflow를 Eino tool contract로 노출하는 방식을 이해합니다.
- GraphTool adapter가 JSON tool arguments를 graph input으로 바꾸고, graph output을 JSON tool result로 돌려주는 경계를 확인합니다.
- 작은 DevOps triage graph를 ReAct Agent에 등록해 agent가 structured workflow를 tool처럼 호출하는 흐름을 확인합니다.
- CLI에서 등록된 tool, GraphTool input shape, final answer를 순서대로 확인합니다.

완료 기준:

- `internal/graphtool`에 학습용 `NewInvokableGraphTool` adapter가 있습니다.
- `internal/llm/graphtool`에 DevOps triage graph와 `devops_triage` tool factory가 있습니다.
- triage graph는 symptom, service, environment를 받아 severity, summary, next actions를 반환합니다.
- `cmd/ch12-graphtool` 예제가 `OPENAI_API_KEY`를 읽어 실제 OpenAI ChatModel 기반 ReAct Agent에 GraphTool을 등록합니다.
- CLI 기본 질문은 한국어 DevOps incident 예시로 구성합니다.
- Unit test는 외부 API 없이 GraphTool adapter, triage graph, CLI formatting을 검증합니다.
- Integration test는 `RUN_EINO_INTEGRATION=1`에서만 실제 OpenAI API를 호출합니다.
- `go test ./...`가 통과합니다.
