# Notes 05-08: Composition

## Chapter 05

- `compose.NewChain[I, O]`는 입력 타입과 출력 타입을 가진 선형 pipeline builder입니다.
- `AppendChatTemplate`은 `map[string]any` 입력을 `[]*schema.Message`로 바꾸고, `AppendChatModel`은 그 메시지를 model에 전달해 `*schema.Message`를 만듭니다.
- Chain은 `Compile(ctx)` 이후 `Runnable`이 되며, `Invoke(ctx, input)`으로 전체 component 순서를 실행합니다.
- Chapter 5의 `chain.Service`는 기존 manual `chat.Service`와 같은 prompt/model 흐름을 Eino Chain으로 표현합니다.
- Chapter 5 CLI는 `.env` 또는 shell의 `OPENAI_API_KEY`로 실제 OpenAI ChatModel을 Chain에 연결합니다.
- `RunChatChainWithTrace`는 trace lambda를 Chain 중간에 넣어 input variables, prompt messages, model response를 관찰합니다.
- 실행 예시는 `go run ./cmd/ch05-chain 'Chain은 Prompt Template과 ChatModel을 어떻게 연결하나요?'`이며, OpenAI ChatModel을 연결하므로 `OPENAI_API_KEY`가 필요합니다.
- API key 없이 흐름을 확인할 때는 `go test ./internal/llm/chain -run 'TestService|TestNewService' -count=1`을 사용합니다.
- 출력의 `1. input variables`, `2. ChatTemplate output messages`, `3. ChatModel output`은 Chain 내부 node를 순서대로 따라가는 학습용 trace입니다.
- Unit test는 fake model로 빠르게 검증하고, 실제 OpenAI 호출은 `RUN_EINO_INTEGRATION=1`일 때만 실행합니다.
- 반복, 조건 분기, tool result를 다시 model에 넣는 흐름은 Chapter 6 Graph에서 더 명시적으로 다룹니다.

```mermaid
flowchart LR
    input["input variables"] --> template["ChatTemplate"]
    template --> model["ChatModel"]
    model --> answer["assistant message"]
```

## Chapter 06

- `compose.NewGraph[I, O]`는 named node와 explicit edge로 실행 흐름을 구성합니다.
- `AddEdge(compose.START, "node")`와 `AddEdge("node", compose.END)`로 graph의 입구와 출구를 연결합니다.
- `compose.NewGraphBranch`와 `AddBranch`는 특정 node 출력값을 보고 다음 node를 선택합니다.
- Chapter 6 Graph는 `route` node에서 calculator 질문과 일반 chat 질문을 분기합니다.
- calculator branch는 `internal/tools.Calculate`를 직접 실행하므로 model을 호출하지 않습니다.
- chat branch는 `prepare_prompt -> ChatTemplate -> ChatModel`로 이어지며, Chain에서 배운 선형 흐름을 Graph의 한 branch로 표현합니다.
- CLI는 선택된 route와 branch별 중간 값을 출력해서 Graph가 실제로 어디로 흘렀는지 보여줍니다.
- 계산 branch 예시는 `go run ./cmd/ch06-graph 'calculate: 9 * (3 + 4)'`이며, CLI가 OpenAI ChatModel을 먼저 구성하므로 `OPENAI_API_KEY`가 필요합니다.
- calculator branch는 route 선택 뒤에는 model을 호출하지 않지만, CLI 시작 시점의 config 검증은 통과해야 합니다.
- 채팅 branch 예시는 `go run ./cmd/ch06-graph 'Graph는 Chain과 언제 다르게 쓰나요?'`입니다.
- API key 없이 흐름을 확인할 때는 `go test ./internal/llm/graph -run 'TestAssistantGraph|TestNewService' -count=1`을 사용합니다.
- 출력의 `selected route`가 calculator인지 chat인지 먼저 보고, branch별 중간 출력을 비교합니다.

```mermaid
flowchart TD
    START([START]) --> route{"route"}
    route -- "계산 질문" --> calculator["calculator"]
    calculator --> END_CALC([END])
    route -- "채팅 질문" --> prepare["prepare_prompt"]
    prepare --> prompt["ChatTemplate"]
    prompt --> trace["trace_prompt"]
    trace --> model["ChatModel"]
    model --> output["model_output"]
    output --> END_CHAT([END])
```

## Chapter 07

- `ChatModel.Stream`은 완성된 `Generate` 응답 대신 `*schema.StreamReader[*schema.Message]`를 반환합니다.
- `StreamReader.Recv()`를 반복 호출하면 assistant message chunk가 순서대로 나오고, `io.EOF`가 나오면 stream이 끝난 것입니다.
- `StreamReader`는 한 번만 읽을 수 있으므로 여러 소비자가 필요하면 읽기 전에 `Copy`를 사용해야 합니다.
- stream을 다 읽었거나 중간에 중단하더라도 `Close()`를 호출해야 합니다.
- Chapter 7의 `streaming.Service.StreamWithHistory`는 `ChatTemplate`이 만든 prompt messages를 `ChatModel.Stream`에 전달합니다.
- `streaming.Service.AskWithHistory`는 CLI가 아닌 test나 service code에서 쓰기 편하도록 chunk를 모아 `streaming.Result.Answer`를 만듭니다.
- 실행 예시는 `go run ./cmd/ch07-streaming 'Streaming은 Generate와 무엇이 다른가요?'`이며, OpenAI ChatModel streaming이라 `OPENAI_API_KEY`가 필요합니다.
- API key 없이 흐름을 확인할 때는 `go test ./internal/llm/streaming -run 'TestChatService.*|TestCollectMessageStream' -count=1`을 사용합니다.
- 출력의 `stream chunks`는 실시간으로 찍히고, 마지막 `final answer`는 같은 chunk를 이어 붙인 결과입니다.
- Unit test는 `fake.StreamingChatModel`로 빠르게 검증하고, 실제 OpenAI 호출은 `RUN_EINO_INTEGRATION=1`일 때만 실행합니다.

```mermaid
flowchart LR
    input["질문 + history"] --> template["ChatTemplate"]
    template --> messages["prompt messages"]
    messages --> model["ChatModel.Stream"]
    model --> reader["StreamReader"]
    reader --> recv["Recv loop"]
    recv --> answer["chunk를 이어 붙인 answer"]
```

## Chapter 08

- Eino callback은 component 실행 lifecycle을 관찰하는 hook입니다.
- `callbacks.NewHandlerBuilder`는 필요한 timing만 등록해 handler를 만듭니다.
- `compose.WithCallbacks(handler)`를 `Runnable.Invoke`에 넘기면 해당 실행에만 callback이 적용됩니다.
- `OnStart`는 component 실행 전 input을 받고, `OnEnd`는 성공 output을 받으며, `OnError`는 component가 error를 반환할 때 호출됩니다.
- `callbacks.RunInfo`에는 node 이름과 component 종류가 들어 있으므로 log, tracing, metrics label로 사용할 수 있습니다.
- callback input/output은 공통 `any` 형태이므로 `prompt.ConvCallbackInput`, `model.ConvCallbackOutput` 같은 helper로 안전하게 변환합니다.
- stream callback의 `StreamReader` copy는 반드시 닫아야 하지만, Chapter 8은 먼저 non-streaming Chain event에 집중합니다.
- Unit test는 fake model로 callback event를 검증하고, 실제 OpenAI 호출은 `RUN_EINO_INTEGRATION=1`일 때만 실행합니다.
- 한국어 예시 질문은 `Eino callback은 observability에 어떻게 도움이 되나요?`입니다.
- 예시 history는 `Chapter 7에서는 무엇을 다뤘나요?` -> `StreamReader를 사용한 streaming 흐름을 다뤘습니다.` 순서로 넣습니다.
- 실행 예시는 `go run ./cmd/ch08-callback-observability 'ChatTemplate과 ChatModel 실행을 callback으로 어떻게 관찰하나요?'`이며, OpenAI ChatModel 실행이라 `OPENAI_API_KEY`가 필요합니다.
- API key 없이 흐름을 확인할 때는 `go test ./internal/llm/observability -run 'TestRunObservableChatChain' -count=1`을 사용합니다.
- 출력의 `callback events`에서 Chain, ChatTemplate, ChatModel의 start/end event가 시간 순서로 기록되는지 확인합니다.

```mermaid
flowchart LR
    input["질문 + history"] --> prompt["ChatTemplate"]
    prompt --> model["ChatModel"]
    model --> answer["assistant answer"]
    recorder["CallbackRecorder"] -. "start/end/error" .-> prompt
    recorder -. "start/end/error" .-> model
    recorder --> events["CallbackEvent 목록"]
```

```mermaid
sequenceDiagram
    participant App
    participant Callback as CallbackRecorder
    participant Template as ChatTemplate
    participant Model as ChatModel

    App->>Callback: OnStart Chain
    App->>Callback: OnStart ChatTemplate
    App->>Template: 질문 + history
    Template-->>App: prompt messages
    App->>Callback: OnEnd ChatTemplate
    App->>Callback: OnStart ChatModel
    App->>Model: prompt messages
    Model-->>App: assistant answer
    App->>Callback: OnEnd ChatModel
    App->>Callback: OnEnd Chain
```

이 sequence에서 실선은 `질문 -> ChatTemplate -> ChatModel -> 답변`이고, callback은 lifecycle event만 받는 관찰자입니다.
