# Chapters 05-08: Composition

## Chapter 05. Chain 구성

목표:

- Eino의 `compose.NewChain`이 component를 선형 pipeline으로 묶는 방식을 이해합니다.
- `ChatTemplate -> ChatModel` 흐름을 compiled `Runnable`로 실행합니다.
- 기존 manual service 호출과 Chain 기반 호출의 차이를 테스트로 비교합니다.

완료 기준:

- `internal/llm/chain`에 Chain service가 있습니다.
- Chain은 `map[string]any -> ChatTemplate -> ChatModel -> *schema.Message` 흐름입니다.
- `cmd/ch05-chain` 예제가 `OPENAI_API_KEY`를 읽어 실제 OpenAI ChatModel 기반 Chain을 실행합니다.
- Integration test는 `RUN_EINO_INTEGRATION=1`에서만 실제 OpenAI API를 호출합니다.
- `go test ./...`가 통과합니다.

## Chapter 06. Graph 구성

목표:

- Eino의 `compose.NewGraph`로 named node와 explicit edge를 구성하는 방법을 이해합니다.
- `AddBranch`로 입력에 따라 다른 node path를 선택하는 흐름을 확인합니다.
- calculator branch와 chat model branch를 나눠 Graph가 Chain보다 어울리는 상황을 학습합니다.

완료 기준:

- `internal/llm/graph`에 Graph service가 있습니다.
- Graph는 `route -> calculator` 또는 `route -> ChatTemplate -> ChatModel`로 분기합니다.
- calculator branch는 model을 호출하지 않고 실제 계산을 수행합니다.
- `cmd/ch06-graph` 예제가 `OPENAI_API_KEY`를 읽어 실제 OpenAI ChatModel 기반 Graph를 실행합니다.
- Integration test는 `RUN_EINO_INTEGRATION=1`에서만 실제 OpenAI API를 호출합니다.
- `go test ./...`가 통과합니다.

## Chapter 07. Streaming

목표:

- Eino `ChatModel.Stream`과 `schema.StreamReader` 사용법을 이해합니다.
- `Recv()` loop로 assistant chunk를 읽고 `io.EOF`에서 종료하는 패턴을 확인합니다.
- 같은 `ChatTemplate` prompt를 streaming model 입력으로 전달합니다.

완료 기준:

- `internal/llm/streaming`에 streaming helper가 있습니다.
- `streaming.Service.StreamWithHistory`는 `ChatTemplate -> ChatModel.Stream` 흐름을 실행합니다.
- `streaming.Service.AskWithHistory`는 chunk를 모아 `streaming.Result`를 반환합니다.
- `cmd/ch07-streaming` 예제가 `OPENAI_API_KEY`를 읽어 실제 OpenAI ChatModel stream을 출력합니다.
- Integration test는 `RUN_EINO_INTEGRATION=1`에서만 실제 OpenAI API를 호출합니다.
- `go test ./...`가 통과합니다.

## Chapter 08. Callback과 Observability

목표:

- Eino callback handler가 component lifecycle을 관찰하는 방식을 이해합니다.
- `compose.WithCallbacks`로 실행 단위 observability를 붙입니다.
- `ChatTemplate -> ChatModel` Chain에서 start/end/error event를 확인합니다.

완료 기준:

- `internal/llm/observability`에 `CallbackRecorder`와 observable Chain helper가 있습니다.
- `callbacks.NewHandlerBuilder`로 start/end/error event를 수집합니다.
- 테스트는 `Chain start -> ChatTemplate start/end -> ChatModel start/end -> Chain end` 순서를 검증합니다.
- `cmd/ch08-callback-observability` 예제가 `OPENAI_API_KEY`를 읽어 실제 OpenAI ChatModel 실행 event를 출력합니다.
- CLI 기본 질문과 history는 한국어 예시로 구성합니다.
- Integration test는 `RUN_EINO_INTEGRATION=1`에서만 실제 OpenAI API를 호출합니다.
- `go test ./...`가 통과합니다.
