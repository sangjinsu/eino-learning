# Chapter Guide

학습은 작은 chapter 단위로 진행합니다. 각 chapter는 외부 API 없이 통과하는 unit test를 우선합니다.

이 문서는 chapter별 목표와 완료 기준으로 가는 index입니다. 대표 실행 명령은 [../docs/progress.md](../docs/progress.md), 개념 설명과 그래프는 [../docs/notes.md](../docs/notes.md)에 둡니다.

## Chapter Groups

| 범위 | 문서 | 초점 |
| --- | --- | --- |
| 01-04 | [chapters/01-04-foundations.md](chapters/01-04-foundations.md) | ChatModel, Prompt Template, OpenAI, Tool Calling |
| 05-08 | [chapters/05-08-composition.md](chapters/05-08-composition.md) | Chain, Graph, Streaming, Callback |
| 09-12 | [chapters/09-12-context-and-agents.md](chapters/09-12-context-and-agents.md) | RAG, MCP, ReAct Agent, GraphTool |
| 13-14 | [chapters/13-14-roadmap.md](chapters/13-14-roadmap.md) | Human-in-the-loop, Mini DevOps Assistant |

## Status Snapshot

| Chapter | 주제 | 상태 |
| --- | --- | --- |
| 01 | Eino 개요와 ChatModel | 완료 |
| 02 | Prompt Template과 Message 설계 | 완료 |
| 03 | OpenAI ChatModel 연동 | 완료 |
| 04 | Tool Calling | 완료 |
| 05 | Chain 구성 | 완료 |
| 06 | Graph 구성 | 완료 |
| 07 | Streaming | 완료 |
| 08 | Callback과 Observability | 완료 |
| 09 | RAG 기초 | 완료 |
| 10 | MCP 기초 | 완료 |
| 11 | ReAct Agent | 완료 |
| 12 | GraphTool | 완료 |
| 13 | Human-in-the-loop | 완료 |
| 14 | Mini Project, DevOps Assistant | 예정 |

## Completion Policy

- 기본 검증은 `RUN_EINO_INTEGRATION=0 OPENAI_API_KEY= go test ./...`로 외부 API 없이 통과해야 합니다.
- 실제 OpenAI 호출은 `RUN_EINO_INTEGRATION=1`을 명시한 integration test에서만 실행합니다.
- 새 chapter는 CLI 예제, unit test, progress entry, note entry를 함께 추가합니다.
