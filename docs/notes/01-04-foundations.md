# Notes 01-04: Foundations

## Chapter 01

- fake ChatModel은 외부 API 없이 Eino의 `ChatModel` 형태를 이해하기 위한 학습용 구현입니다.
- `chat.Service`는 `model.BaseChatModel`에만 의존하므로 나중에 OpenAI ChatModel로 교체할 수 있습니다.
- 실행 예시는 `go run ./cmd/ch01-chatmodel "Eino는 어떤 문제를 해결하나요?"`처럼 질문을 CLI argument로 전달합니다.
- 출력은 fake 응답 하나뿐이지만, 이 단순함 덕분에 service가 model interface를 호출하는 최소 구조를 먼저 확인할 수 있습니다.
- `OPENAI_API_KEY`는 Chapter 03 integration test에서만 사용합니다.

```mermaid
flowchart LR
    question["질문"] --> service["chat.Service"]
    service --> fake["fake.ChatModel"]
    fake --> answer["고정 응답"]
```

## Chapter 02

- `prompt.ChatTemplate`은 변수 map을 받아 `[]*schema.Message`를 생성합니다.
- 이번 장의 기본 template은 system prompt, optional history, user question 순서로 메시지를 만듭니다.
- `schema.MessagesPlaceholder("history", true)`를 사용하면 history가 없을 때도 같은 template을 재사용할 수 있습니다.
- `chat.Service`는 template이 만든 메시지 목록을 `ChatModel.Generate`에 전달합니다.
- 실행 예시는 `go run ./cmd/ch02-prompt-template 'Prompt Template은 어떤 메시지를 만드나요?'`입니다.
- 출력의 `messages sent to model`은 template 결과를 직접 보여주므로 role 순서와 현재 질문 위치를 확인하기 좋습니다.

```mermaid
flowchart LR
    vars["question + history"] --> template["ChatTemplate"]
    template --> messages["messages"]
    messages --> model["ChatModel.Generate"]
```

## Chapter 03

- OpenAI provider는 `github.com/cloudwego/eino-ext/components/model/openai`의 `NewChatModel`로 생성합니다.
- `chat.Service`는 provider 종류를 모르고 `model.BaseChatModel`만 사용하므로 fake model과 OpenAI model을 같은 경계로 다룰 수 있습니다.
- `RUN_EINO_INTEGRATION=1`이 없으면 실제 OpenAI API 호출 test와 CLI 실행은 건너뜁니다.
- `.env`는 repo root에서 자동으로 읽으며, shell 환경 변수가 있으면 `.env`보다 우선합니다.
- API key는 `OPENAI_API_KEY` 환경 변수에서 읽고 코드, 테스트, fixture에 저장하지 않습니다.
- 실행 예시는 `go run ./cmd/ch03-openai-chatmodel 'Eino ChatModel은 어떤 역할인가요?'`입니다.
- `RUN_EINO_INTEGRATION=1`이 없으면 설정 안내만 출력되므로, 학습자는 실제 과금 호출 전에 설정 gate를 확인할 수 있습니다.

```mermaid
flowchart LR
    env["OPENAI_* 설정"] --> factory["NewChatModel"]
    factory --> model["OpenAI ChatModel"]
    model --> service["chat.Service"]
```

## Chapter 04

- Eino tool은 model에 제공할 `schema.ToolInfo`와 실행 함수인 `InvokableRun`을 함께 가집니다.
- `model.ToolCallingChatModel.WithTools`는 tool schema가 붙은 새 model instance를 반환합니다.
- Chapter 4의 전체 흐름은 `WithTools` -> first `Generate` -> `ToolCalls` -> `ToolsNode` -> `ToolMessages` -> second `Generate`입니다.
- `schema.ToolCall`은 assistant message에 들어가는 실행 요청이고, `schema.ToolMessage`는 tool 실행 결과입니다.
- 이번 장의 `calculator` tool은 문자열을 실행하지 않고 Go expression AST를 평가해 실제 산술 계산을 수행합니다.
- `calculator`는 `+`, `-`, `*`, `/`, 괄호, unary `+/-`만 허용하고 함수 호출, identifier, division by zero는 error로 거부합니다.
- `compose.ToolsNode`는 assistant message 안의 tool call을 실행하고 tool call id가 연결된 tool message 목록을 반환합니다.
- 실행 예시는 `go run ./cmd/ch04-tool-calling '15 * (2 + 6)'`이며, model-backed tool calling이라 `OPENAI_API_KEY`가 필요합니다.
- API key 없이 흐름을 확인할 때는 `RUN_EINO_INTEGRATION=0 go test ./internal/llm/toolcalling ./internal/tools`를 사용합니다.
- 출력은 `model tool calls` -> `tool messages` -> `final answer` 순서라서 model 요청, tool 실행, 최종 응답의 두 번 Generate 흐름을 분리해서 볼 수 있습니다.
- Unit test는 scripted fake tool-calling model을 사용하고, 실제 OpenAI 호출은 `RUN_EINO_INTEGRATION=1`일 때만 실행합니다.

```mermaid
flowchart LR
    model1["first Generate"] --> call["ToolCall"]
    call --> tool["ToolsNode"]
    tool --> msg["ToolMessage"]
    msg --> model2["second Generate"]
```
