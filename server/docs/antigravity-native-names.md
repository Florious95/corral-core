# Requirement 101 amendment: bound Antigravity manual names

The shared tmux-field algorithm remains `internal/sessionname.Resolve`. It is
pure and provider-independent. The only native-authority exception is in the
API projection: when canonical `provider == "antigravity"`, a non-empty manual
rename from that foreground process's held presence UUID overrides **Name only**.
Provider identity alone and nodeprobe `session_name` never override Name.

The binding is fail-closed: exactly one descendant with comm basename
`antigravity` must be in the pane tty's foreground pgid, and exactly one held
`antigravity-cli/presence/<uuid>.lock` must identify the conversation. Agynames
uses kern.proc.all and in-process libproc, not ps/lsof forks or periodic polling.
PID and start time identify a process incarnation. This foreground rule is a
strict subset of nodeprobe's broader shell-held '+' fallback; uncertain cases
retain the existing name rather than guessing.

Only the owned, non-symlink, regular `annotations/<uuid>.pbtxt` is read, capped
at 4096 bytes. It must contain exactly one valid UTF-8 prototext string title.
Decode supported quote/backslash, newline/tab, octal, hex and Unicode escapes.
Oversized, malformed, missing, empty or ambiguous data means no override.
Manual names are verbatim: strip only C0/C1/ESC control characters, never trim,
split delimiters, remove quotes/status glyphs, filter noise labels or truncate.
A control-only or Unicode-whitespace-only name falls back; surrounding whitespace on a meaningful name remains verbatim. No annotation/no manual name retains Resolve:
for a normal agy window this is project basename, then 未命名会话. An auto-summary
after the first model turn is not an authority here and has not been verified.

Ref, WindowName, WindowIndex, Title, SessionName, activity, health and geometry
are unchanged. Notifications with a native override use the same verbatim
projection; the existing notification fallback behavior remains for other names.
The SessionName pointer-comparison issue is deliberately out of scope.

One kqueue actor watches annotations/presence directories, the bound file,
each process's own timestamped cli-*.log vnode (never cli.log or log bodies),
and EVFILT_PROC NOTE_EXIT. Existing-log resume re-scans only that PID's FDs.
Per-PID work uses a fixed first-event 50ms merge window, never a postponing
trailing debounce: at most 20 rescans/second per active PID; rates add across
PIDs. No-event idle blocks indefinitely; agy's own background writes can wake it.
No user/agy configuration is required.

Parent watches are armed before file open/fstat, independent O_NOFOLLOW read,
and path inode re-check. Replacement mismatches cause bounded re-arm/re-read;
ENOENT/ESTALE are normal per-file races, not watcher-loop failures. The already
armed parent provides any pending create/replace event, without periodic retry.
Tests force replacements in all three handshake gaps and verify surviving
files remain watched. Kevent udata carries unique registration generations;
stale generations are discarded, and all closes/re-arms wait until a delivered
batch has been classified. NOTE_EXIT removes both the binding and ref signature,
so a restart under the same shell between two scans is rebound even if the
pane signature never visibly changed.

Title changes wake the existing host/workspace scan coordinators. A scan
publishes one immutable catalog/observation/native-title snapshot; a changed
Name produces one changed_sessions item and one change-only Level2 frame.
Only event-originated changes invoke onChange. Request-originated projections never wake either coordinator, even if two callers temporarily disagree on provider; they converge through their normal existing scans. Shutdown does not notify. Unchanged projections never create a feedback/cadence storm. A real process/FD I/O error is not a permanent negative cache: retain last-good bindings/listeners and flag retry on the next existing scan. A successful scan finding no lock/root remains an event-driven cached negative/pending state.

The event sources are measured on Antigravity CLI 1.5.22. Every agy upgrade must
retest private-fixture rename/new/resume (including empty conversations)/exit.
Activity comes from the confirmed foreground process's current presence UUID in
`conversation_summaries.db`. Existing L1/L2 scans batch indexed reads in one
short-lived, read-only connection per root, and share the result for up to
500 ms while the binding set is unchanged.
The SQLite VFS never creates or deletes WAL/SHM; last-writer cleanup may be
skipped if its exit overlaps a reader. No screen, log body, new timer or fork.

The validated pairs are RUNNING/1 and IDLE/0, both with `killed=0`. A confirmed
unambiguous but fresh or not-yet-materialized session is idle; a malformed row,
binding conflict, untrusted file or query error is unknown. Other providers
retain the nodeprobe authority.
