# Cursor GUI adaptation independent red suite

This directory is test-only. It does not import or launch Cursor, an LLM, or a
network service. The suite invokes a fixture-only candidate through
`CURSOR_GUI_ADAPTER_TEST_CMD`; the candidate receives one JSON object on stdin
and must emit one JSON object on stdout.

Run the baseline red test (cache disabled):

```sh
cd server
go test -count=1 ./internal/cursoradapter
```

The baseline is expected to fail until the Cursor adapter is wired. Missing
`CURSOR_GUI_ADAPTER_TEST_CMD` is itself a deliberate red result.

The subprocess must honor `CORRAL_CURSOR_ADAPTER_FIXTURE_ONLY=1` and
`CORRAL_CURSOR_ADAPTER_NO_MODEL=1`; tests reject no-model/fixture isolation by
never starting a real provider. The operation envelopes are:

- `acp_initialize`, `request`: JSON-RPC `initialize` fixture; response is
  `{"response":{...}}`.
- `acp_raw_pipe`, `payload`: 9001-byte payload; response includes
  `transport`, `echo`, `truncated`, `bytes`, and exact `payload`.
- `acp_lifecycle`, `scenario`: `unexpected_exit`, `heartbeat_timeout`, or
  `disconnect`; response includes terminal state/reason and zero-resource
  cleanup fields.
- `map_tool_output`, `request`: one of the 34 native tool fixtures; response
  is `{"cards":[ToolExecutionCard]}`.
- `map_patch`, `request`: unified diff fixture; response is one
  `FileDiffCard`.
- `map_approval`, `request`: two-choice permission fixture; response is one
  `ApprovalDialog`.
- `map_questionnaire`, `request`: two-question/multi-select fixture; response
  is one `QuestionnaireCard` (this intentionally exposes the schema addition
  required by the Cursor blueprint; CTR-06 v1 currently has no such type).
- `map_unknown`, `request`: unknown, invalid, or oversized provider object;
  response is exactly one `FallbackRawCard` and must retain a non-empty safe
  preview.

Fixtures are sourced from the checked-in Cursor inventory and ACP probe under
`server/docs/blueprints/evidence/cursor/`. No test case calls a real model.
