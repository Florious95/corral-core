# Cursor GUI acceptance README (superseded location)

The independent suite moved to `server/acceptance/cursor_gui` under
`CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md`. This old internal test package and
its fixture runner are retained only as historical red-test material; its
fake transport/lifecycle output is **not** evidence of native ACP transport,
provider behavior, or UI acceptance.

## Public fixture/input boundary

The only frozen native boundary is `CURSOR-ACP-GO-API-v1`:

- JSON-RPC request: `jsonrpc`, non-null `id`, `method`, optional object/array
  `params`;
- response: original `id`, exactly one `result`/`error`;
- notification: `method` and optional `params`, without `id`;
- `id=0`, explicit `result:null`, duplicate keys, invalid UTF-8, missing LF,
  oversized frames, and trailing objects retain their specified distinctions.

Native Cursor `tool_call`, permission, question, diff, and thinking request
objects have no frozen protobuf/proprietary field layout in the public API.
A fixture runner must carry them as opaque JSON; it must not invent fields or
claim an ACP standard shape.

Only normalized 1.1 outputs have a public field contract:

- `ToolExecutionCard.body`: `tool_name`, `execution_id`, status, bounded
  previews/resources, exit/timestamps; queued/running has null exit code.
- `FileDiffCard.body`: relative files/hunks, `truncated`, nullable
  `diff_resource`; a truncated diff requires a complete Blob with path, size,
  SHA-256, media type, and expiry as completeness/integrity proof.
- `ApprovalDialog.body`: `approval_id`, `scope_text`, exactly
  `allow_once|deny`, expiry, state. Native permission input remains opaque.
- `QuestionnaireCard.body`: questionnaire/instance/turn identity, intro,
  questions/options, required and single/multi-select flags, state,
  native-delivery state, expiry, resolution, and answers. `skip`/`cancel`
  decisions carry no answers.
- `ThinkingCard.body`: public-provider event identity, bounded preview,
  legal state/end-reason pair, and optional complete content Blob. No public
  event means no thinking card; EOF is `interrupted`.

The authoritative 1.1 schemas are under `server/docs/schemas/1.1/`.

The v1.1 `Client.FlushNotifications(ctx)` barrier captures a notification
prefix, waits for callbacks already running in that prefix, and does not wait
for later notifications. Context cancellation cancels only that waiter;
transport close/gap returns an explicit error. The reader and reverse RPC
handling remain live while it waits. Callbacks must not re-enter Flush.
