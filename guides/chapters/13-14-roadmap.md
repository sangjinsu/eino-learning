# Chapters 13-14: Roadmap

## Chapter 13. Human-in-the-loop

목표:

- Agent 또는 Graph 실행 중 사람의 승인, 수정, 재개가 필요한 지점을 학습합니다.
- 자동 실행과 수동 승인의 경계를 작은 예제로 확인합니다.
- 외부 시스템을 실제로 변경하지 않는 안전한 approval flow를 우선합니다.
- DevOps incident triage 후 위험한 next action을 approval interrupt로 멈추고 checkpoint로 재개합니다.

완료 기준:

- `internal/llm/humanloop`에 approval interrupt와 resume을 감싼 service가 있습니다.
- `cmd/ch13-human-loop` 예제가 approval request, reviewer decision, final result를 출력합니다.
- Human approval이 필요한 흐름을 unit test로 재현합니다.
- 기본 검증은 외부 API 없이 통과합니다.
- 실제 provider 또는 외부 호출은 사용하지 않습니다.

## Chapter 14. Mini Project, DevOps Assistant

목표:

- 앞 장에서 만든 ChatModel, Prompt, Tool Calling, Graph, RAG, MCP, Agent, GraphTool 개념을 작은 DevOps Assistant로 연결합니다.
- 운영 질문에 대해 검색, triage, tool 호출, 안전한 next action 제안을 조합합니다.
- 실서비스 변경 대신 읽기/요약/제안 중심의 안전한 assistant로 제한합니다.

완료 기준:

- 여러 chapter의 구성 요소를 재사용하는 end-to-end 예제가 있습니다.
- 기본 검증은 외부 API 없이 통과합니다.
- 실제 OpenAI 호출은 opt-in integration test로만 실행합니다.
