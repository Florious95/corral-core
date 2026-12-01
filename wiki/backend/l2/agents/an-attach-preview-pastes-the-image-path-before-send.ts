import parent from '@native/backend/l1/input/images-sent-from-the-phone-land-on-the-host';
import scenario from '@native/backend/e2e/e2e-agents-an-image-picked-on-the-phone-is-pasted-before-the-message-is-sent';
import t0 from '@repo/server/internal/api/attach_preview_test.go';
import t1 from '@repo/server/internal/api/attach_preview_api_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/an-attach-preview-pastes-the-image-path-before-send.md',
  title: {
    en: 'attach_preview pastes an image path into a subscribed pane at once and records it, so a later input with the same attachment_path waits only for what is left of the 2-second settle time',
    zh: 'attach_preview 立即把图片路径贴进已订阅的面板并记录下来，之后 attachment_path 相同的 input 只需等待 2 秒沉降时间的剩余部分',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`attach_preview\` \`{ref, path}\` on an authenticated connection.
- A later \`input\` \`{req_id, ref, text?, attachment_path}\` on the same server for the same \`ref\`.

**State / Branches**
- \`ref\` or \`path\` empty: refused by the codec with \`error\` code \`invalid_field\`.
- This connection is not subscribed to \`ref\`: \`error\` \`{code:"session_not_found", reason:"not subscribed to session"}\`.
- \`ref\` not in the catalog: \`session_not_found\` with reason \`unknown session ref\`.
- The pane is gone: \`session_not_found\` with reason \`pane unavailable\`. Any other paste failure: \`internal\` with reason \`attach preview failed\`.
- Success: the path alone is pasted into the pane as a bracketed paste with no Enter, the server records \`(ref, path, time)\` and replaces any earlier record for that \`ref\`, and no frame is sent; the path appears in the mirror stream.
- Later \`input\` with a non-empty \`attachment_path\`:
  - A record for the \`ref\` with the byte-identical path: the record is removed, the path is not pasted again, the text (if any) is typed, the server waits for what remains of the 2 s settle time since the preview (0 once 2 s or more have passed), then sends one Enter and \`input_ack\` ok.
  - No record, or a record with a different path: the record is left in place, the path is pasted as its own bracketed paste, the text is typed, the full 2 s settle time is waited, then one Enter and \`input_ack\` ok.

**Boundary Rules**
- Remaining wait = 2 s minus the time since the preview, never below 0: 0 elapsed → 2 s; 1 s → 1 s; 2 s → 0; 7 s → 0.
- A record is used at most once. A mismatched lookup does not remove it, and a second preview for the same \`ref\` replaces the first one.
- Records are kept per server, not per connection, and have no expiry; they disappear only when consumed or replaced.
- The server never clears a pasted path from the pane, even when no \`input\` follows.

**Expected Output / Refusal**
- \`attach_preview\` for an unsubscribed ref: \`error\` code \`session_not_found\`. For a pane killed after subscribing: an \`error\` frame.
- Preview \`/host/PREVIEW_MARKER_1.png\` on a subscribed cat pane: \`PREVIEW_MARKER_1.png\` appears in the mirror.
- Preview, wait 2.2 s, then \`input\` with that path: \`input_ack\` ok within 500 ms. Preview then \`input\` at once: \`input_ack\` ok after no less than 1.7 s.
- Preview \`/host/OLD_MARKER_4.png\`, then \`input\` with \`/host/NEW_MARKER_5.png\`: \`NEW_MARKER_5.png\` appears in the mirror and \`input_ack\` is ok.
- Record \`/host/a.png\`, look up \`/host/b.png\`: miss, and \`/host/a.png\` is still found afterwards; record \`a\` then \`b\`: \`a\` misses and \`b\` hits; a hit 20 ms after recording reports at least 20 ms elapsed, and a second lookup misses.

**Primary witness**: the five cases of attach_preview_test.go (record, lookup and remaining-wait rules) and the eight cases of attach_preview_api_test.go (white-box journeys on a real tmux cat pane), all GREEN in both ledger runs. The empty \`ref\` and empty \`path\` refusals are codec rules, witnessed by TestAttachPreviewValidate in json_test.go, which the envelope contract imports. Three limits apply. TestRemainingSettleDelay computes its expectations from the production constant, so the literal 2 s comes from the code. TestInputWithMatchingPreviewSkipsRepaste does not prove that no second paste happens, as its own comment says. TestAttachPreviewPastesIntoMirrorWithNoAck does not check that no frame is sent.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证的连接上发送 \`attach_preview\` \`{ref, path}\`。
- 之后在同一服务器上，针对同一 \`ref\` 发送 \`input\` \`{req_id, ref, text?, attachment_path}\`。

**状态与分支**
- \`ref\` 或 \`path\` 为空：由编解码器以 code 为 \`invalid_field\` 的 \`error\` 拒绝。
- 本连接未订阅该 \`ref\`：\`error\` \`{code:"session_not_found", reason:"not subscribed to session"}\`。
- \`ref\` 不在目录中：\`session_not_found\`，reason 为 \`unknown session ref\`。
- 面板已不存在：\`session_not_found\`，reason 为 \`pane unavailable\`。其他粘贴失败：\`internal\`，reason 为 \`attach preview failed\`。
- 成功：只把路径本身以括号粘贴的方式贴进面板，不回车；服务器记录 \`(ref, path, 时间)\`，覆盖该 \`ref\` 先前的记录；不发送任何帧；路径出现在镜像流中。
- 之后 \`attachment_path\` 非空的 \`input\`：
  - 该 \`ref\` 有记录且路径逐字节相同：删除记录，不再粘贴路径，输入文字（如有），等待自预贴以来 2 秒沉降时间的剩余部分（已过 2 秒或更久则为 0），然后发送一次回车并回复 ok 的 \`input_ack\`。
  - 没有记录，或记录的路径不同：记录保留不动，路径作为单独的一次括号粘贴贴入，输入文字，等待完整的 2 秒沉降时间，然后发送一次回车并回复 ok 的 \`input_ack\`。

**边界约束**
- 剩余等待 = 2 秒减去自预贴以来的时间，下限为 0：已过 0 → 2 秒；1 秒 → 1 秒；2 秒 → 0；7 秒 → 0。
- 一条记录最多使用一次。路径不符的查找不会删除它；同一 \`ref\` 的第二次预贴会覆盖第一次。
- 记录按服务器保存，不按连接保存，也没有过期时间；只有被使用或被覆盖时才消失。
- 即使之后没有 \`input\`，服务器也从不清除已贴进面板的路径。

**预期输出与拒收条件**
- 对未订阅引用发送 \`attach_preview\`：code 为 \`session_not_found\` 的 \`error\`。订阅后面板被杀：收到一个 \`error\` 帧。
- 在已订阅的 cat 面板上预贴 \`/host/PREVIEW_MARKER_1.png\`：\`PREVIEW_MARKER_1.png\` 出现在镜像中。
- 预贴后等待 2.2 秒，再发送带该路径的 \`input\`：500 毫秒内收到 ok 的 \`input_ack\`。预贴后立即发送 \`input\`：ok 的 \`input_ack\` 不早于 1.7 秒到达。
- 预贴 \`/host/OLD_MARKER_4.png\`，再发送带 \`/host/NEW_MARKER_5.png\` 的 \`input\`：\`NEW_MARKER_5.png\` 出现在镜像中，\`input_ack\` 为 ok。
- 记录 \`/host/a.png\` 后查找 \`/host/b.png\`：未命中，之后仍能找到 \`/host/a.png\`；先记录 \`a\` 再记录 \`b\`：\`a\` 未命中、\`b\` 命中；记录后 20 毫秒命中时报告的已过时间至少为 20 毫秒，第二次查找未命中。

**主见证**：attach_preview_test.go 的五个用例（记录、查找与剩余等待规则）以及 attach_preview_api_test.go 的八个用例（真实 tmux cat 面板上的白盒旅程），两次账本运行中均为绿。\`ref\` 为空与 \`path\` 为空的拒绝属于编解码规则，由 json_test.go 中的 TestAttachPreviewValidate 见证，该文件由信封契约导入。有三处局限：TestRemainingSettleDelay 用生产常量计算期望值，所以 2 秒这个字面值来自代码；TestInputWithMatchingPreviewSkipsRepaste 如其注释所说，并不能证明没有第二次粘贴；TestAttachPreviewPastesIntoMirrorWithNoAck 并不检查是否没有发出帧。`,
  },
  scripts: [t0, t1],
} satisfies L2;
