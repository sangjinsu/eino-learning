# Notes 13-14: Human Loop And Project

## Chapter 13

- Human-in-the-loop는 graph 실행 중 사람이 판단해야 하는 지점에서 실행을 멈추고, 같은 checkpoint에서 reviewer decision으로 재개하는 흐름입니다.
- 이번 장은 외부 API 없이 `compose.Graph`만 사용합니다. prod critical incident는 approval request를 만들고, staging warning은 자동 완료됩니다.
- `checkpointID`는 저장된 실행 상태를 다시 찾는 key이고, `interruptID`는 재개할 중단 지점을 가리키는 target입니다.
- `compose.StatefulInterrupt`는 approval request를 사용자에게 보여주면서, resume에 필요한 incident state를 checkpoint에 저장합니다.
- `compose.ResumeWithData`는 reviewer decision을 특정 interrupt target에 전달합니다.
- 실행 예시는 `go run ./cmd/ch13-human-loop`이며, 거절 흐름은 `go run ./cmd/ch13-human-loop reject`로 확인합니다.
- API key 없이 흐름을 확인할 때는 `go test ./internal/llm/humanloop ./cmd/ch13-human-loop -count=1`을 사용합니다.
- 출력의 `approval request`에서 interrupt id와 proposed action을 확인한 뒤, `final result`에서 reviewer decision이 action 실행 여부로 반영되는지 봅니다.

```mermaid
sequenceDiagram
    participant CLI
    participant Graph
    participant Store as Checkpoint Store
    participant Human as Reviewer

    CLI->>Graph: Invoke incident with checkpointID
    Graph->>Graph: triage severity and proposed action
    Graph->>Store: save state via StatefulInterrupt
    Graph-->>CLI: interruptID + approval request
    CLI->>Human: show proposed action
    Human-->>CLI: approval decision
    CLI->>Graph: ResumeWithData(interruptID, decision)
    Graph->>Store: load checkpointID
    Graph->>Graph: apply reviewer decision
    Graph-->>CLI: final result
```

이 흐름에서 `interruptID`와 `checkpointID`를 섞으면 안 됩니다. `checkpointID`는 어느 실행 상태를 이어갈지 정하고, `interruptID`는 그 실행 안에서 어떤 사람 개입 지점에 데이터를 넣을지 정합니다.

## Chapter 14

- Chapter 14는 앞 장의 ChatModel, Prompt, Tool Calling, Graph, RAG, MCP, Agent, GraphTool, Human-in-the-loop를 작은 DevOps Assistant로 묶는 mini project입니다.
- v1 범위는 실서비스 변경이 아니라 읽기, 요약, triage, 승인 필요한 next action 제안으로 제한합니다.
