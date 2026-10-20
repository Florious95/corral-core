# Cursor GUI 1.1 independent acceptance suite

This directory is the Tester-only suite defined by
`server/docs/contracts/CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md`. Run from the
private worktree's `server/` directory:

```sh
go test -count=1 -json ./acceptance/cursor_gui
```

The tests import only frozen host seams from `internal/cursoracp` and
`internal/cursorprovider`; they do not launch Cursor, an LLM, tmux, or a
network provider. The `native` fixtures are offline transport doubles only.
Runtime, HTTP/WS, and Android/Desktop gates remain separate and are not
implied by a passing codec/client test.

## Public input/output boundary (no guessed native shape)

The ACP boundary accepts a JSON-RPC/NDJSON `Message`:

- request: `jsonrpc`, non-null `id`, `method`, optional object/array `params`;
- response: same `jsonrpc` and original `id`, exactly one of `result`/`error`;
- notification: `jsonrpc`, `method`, optional `params`, no `id`;
- native `tool_call`, permission, question, diff, and thinking payloads are
  provider data. Their detailed provider request object is **not frozen** by
  the public Go API or CTR-1.1. Tests must preserve such data as opaque JSON
  and must not invent a protobuf/proprietary field layout.

The normalized, public card shapes are the only asserted fields:

- `ToolExecutionCard.body`: `tool_name`, `execution_id`, status
  (`queued|running|succeeded|failed|cancelled|unknown`), bounded previews,
  resources, exit/timestamps. `queued/running` require a null exit code.
- `FileDiffCard.body`: relative `files[]` with `path`, nullable `old_path`,
  `status`, hunks (`old_start/old_lines/new_start/new_lines/lines`), plus
  `truncated` and nullable `diff_resource`. If `truncated=true`, the complete
  diff Blob is required; Blob `path`, byte `size`, SHA-256, media type and
  expiry are the completeness/integrity proof. A native patch string alone is
  not proof of complete content.
- `ApprovalDialog.body`: `approval_id`, `scope_text`, exactly two choices
  `allow_once|deny`, expiry and state. The native permission request is
  opaque; do not infer fields from a guessed provider payload.
- `QuestionnaireCard.body`: `questionnaire_id`, `instance_id`, `turn_id`,
  intro, questions (`question_id`, prompt, options (`option_id`, label),
  `allow_multiple`, `required`), state, `native_delivery`, expiry, resolution
  and answers. `QuestionnaireDecision` requires session/questionnaire/instance
  identity and revision; only `answer` carries `answers`, while `skip` and
  `cancel` must not.
- `ThinkingCard.body`: public provider event projection only: segment/instance/
  turn identity, `source=provider_public`, legal state/end-reason pair,
  bounded preview, completeness and optional content Blob. No card may be
  fabricated without a public native event; EOF maps to `interrupted`.

`Client.FlushNotifications(ctx)` is an explicit prefix barrier: it captures
notifications accepted before its linearization point, waits for that prefix
including a callback already running, and does not extend to later
notifications. A canceled context cancels only that waiter; a bottom-layer
Close/gap is an explicit error. The reader, reverse RPCs, and notification
worker remain live while the barrier waits. `OnNotification`/`OnRequest` must
not re-enter Flush; the suite does not require goroutine-ID magic to detect
that caller error. The tests use channel-gated `testing/synctest` bubbles and
no sleeps.

## CL-01 session identity cases

`session/load` uses the already authorized request `sessionId` when its
successful object omits that field (including `{}` and config-only results).
An explicitly present field must be a non-empty string equal to that request
ID. Null, empty, wrong-type, different, non-object, absent-result, RPC-error,
and mismatched-RPC-id responses are rejected without falling back to
`session/new`. `session/new` independently requires a non-empty returned
`sessionId`. The replay case sends target and background `session/update`
notifications before the load response and asserts the authorized load path;
no update is allowed to act as an identity substitute.

The public 1.1 schemas and examples are inputs, not a substitute for the
private mutation/property cases. The suite must report NOT_RUNNABLE rather than
claim a product pass when a runtime/HTTP/WS adapter entrypoint is not yet
available.
