# Internal Cursor Provider (M0/M1)

Host-only implementation. **No HTTP/WS profile router or client UI is enabled by
this package.** Pi, existing WS routes and the existing terminal bridge are not
modified. No model is started by `Start`; its transport is supplied by the host.

## Public host seam

- `OpenStore(absolutePrivateDir)` owns one exclusive bounded archive. The host
  binds it to one authorized Corral session/workspace. Close it only after the
  Adapter's `Done` closes.
- `Start(ctx, io.ReadWriteCloser, Options)` performs initialize v1, existing
  `cursor_login` authentication and explicit new/load. New never substitutes for
  failed load. `Options.Disclosure` is mandatory: it must reject secrets and must
  not mutate source bytes. It is not a default-allow sanitizer.
- `BeginPrompt(ctx, expectedInstanceID, operationID, text)` persists an admission
  and returns a queryable `TurnOperation` immediately. The short caller context
  is not the native prompt's lifetime. Duplicate IDs do not resend; changed
  content/instance conflicts. `Operation` projects interrupted old instances as
  unknown, never as a new execution.
- `Cancel(ctx, expectedInstanceID)` admits one cancellation intent for the active
  turn. Its write cannot overtake the prompt or leak into a subsequent turn.
  Only the original prompt's native `cancelled` result establishes cancellation.
- `Decide(Decision, Authority)` performs the shared durable interaction CAS.
  Authority/current-writer values and `Recheck` come from authenticated host
  policy, not client JSON. Guards recheck queued answers at native write start.
- `State`, `Manifest`, `Interaction`, `Events`, `Err`, `Done`, `Close` expose the
  internal instance. `Close` initiates disposal; `Done` confirms cooperative
  projection cleanup. Callbacks must be synchronous/cooperative and must not
  block waiting for Adapter lifecycle completion.

`Events` is the host's bounded projection stream. A host archiver must drain it
independently of phone subscriptions; stopping a phone reader must not dispose
this Adapter. Network integration must still apply profile/epoch/auth/Blob
checks and the 16KiB WS budget. Internal structs are not replacement wire types.

## Native tmux binding

`NewTmuxTransport` requires an explicit existing socket/session, authorized cwd,
verified absolute official executable and private scratch. It creates only a new
pane running the native `agent acp` command through ordinary shell redirection.
No private Agent launcher, automatic login, force/yolo or model selection exists.

Raw/no-echo is set before input. Output reuses the existing shared `pipe-pane`
fanout; input uses one persistent `tmux -C` client per socket, with
`ignore-size,no-output`, complete serialized hex writes and bounded acknowledgments.
There is no per-token subprocess or idle process polling. Stderr is drained
separately; diagnostics store byte operands only, not possibly secret stderr
content, with an 8MiB × 3 bound. Close restores termios only on matching pane/PID/
owner identity, releases its fanout/control references and preserves the native
user-owned Agent. A known stolen/dead output pipe is not detached again.

## Surface truth

- ACP tool call/update shapes share one generic converter for the versioned 34
  native branches. IDs are host UUIDs; omitted/null patches preserve fields;
  content replaces, not appends. `completed` without result proof is `unknown`.
  Explicit typed error/rejection/nonzero exit wins over a completion marker.
- Only public `agent_thought_chunk` creates ThinkingCard. Boundaries seal one
  segment; EOF is interrupted. `FlushNotifications` succeeds, local projection
  checks pass and the original turn still matches before a turn is closed.
- Permission choices map opaque native allow-once/reject-once options. Plans use
  accepted/rejected/cancelled, never `-32601` as rejection. Questionnaires have
  independent IDs, exact required/single/multiple-choice validation and delivery
  state. Old-reader downgrade is pure display and never cancels a capable peer.
- `MapTrustedPatch` requires an already audited complete unified patch. It checks
  paths/counts, retains original coordinates and archives complete source.
  Ordinary ACP oldText/newText fragments **never** acquire invented line numbers
  or FileDiffCard status. Real full-file provenance remains the blueprint's M2
  probe/authorized-snapshot responsibility.
- Unknown/invalid/oversized allowed content is read-only FallbackRawCard with
  complete archived source. Disclosure denial is a security failure, not a
  readable fallback. Nothing fetches URLs, reads model-suggested files or applies
  patches. Artifacts/config/model controls are not advertised without implementation.

The store has a 256MiB/8192-entry hard bound and 64MiB per Blob; individual
records/cards are at most 1MiB. Exceeding limits fails visibly rather than silently
losing data. This is an internal bounded archive, not the later million-item
window database. Blob paths are logical references until an authorized host
Blob route is integrated; constructing a reference does not expose an endpoint.

## Offline verification

```sh
cd server
go test -count=1 -race ./internal/cursoracp ./internal/cursorprovider
```

Tests use net.Pipe, channel/synctest gates and explicit local fixture executables
on self-verified private tmux sockets. They never invoke a real model. Native
Cursor authenticated business behavior and Android/Desktop/iOS acceptance remain
separate later milestones; mock conformance is not evidence of those outcomes.
