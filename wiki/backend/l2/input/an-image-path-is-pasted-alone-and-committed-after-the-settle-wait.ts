import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-typing-keys-raw-bytes-and-images-reach-the-agent-with-a-receipt';
import t0 from '@repo/server/internal/bridge/inject_attachment_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'An image path is pasted alone as a bracketed paste, any caption is typed separately, and Enter is sent only after the paste has had time to settle',
    zh: '图片路径单独以括号粘贴送入，说明文字另行键入，粘贴有足够时间沉降后才发送回车',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`attach_preview\` {\`ref\`, \`path\`}: paste the path ahead of sending.
- \`input\` with a non-empty \`attachment_path\` and an optional \`text\` caption: commit the image message. The server picks "after preview" when it holds a preview record for the same ref and path, otherwise the full paste.

**State / Branches**
- Preview paste: existence check, then \`load-buffer -b tb-<pid>-<seq> -\` with exactly the path on stdin, then \`paste-buffer -b <buf> -t <pane> -d -p\`. No \`send-keys\`, no wait, nothing already in the pane is cleared.
- Full paste: existence check; paste the path alone as above; if the caption (CR removed) is non-empty, \`send-keys -t <pane> -l -- <caption>\`; wait 2 s; one \`send-keys -t <pane> Enter\`.
- After preview: existence check; no buffer call at all; caption typed if non-empty; wait only the remaining part of the 2 s settle window (zero or negative → no wait); one Enter.
- Empty \`attachment_path\`: exactly the same tmux calls as the whole-message path.
- Empty caption: no \`-l\` call is made.

**Boundary Rules**
- The path and the caption never share one paste.
- The paste settle delay is 2 s; the after-preview wait is never upgraded to the full delay.
- A pane that no longer exists fails the existence check before any paste.

**Expected Output / Refusal**
- Path \`/host/img.png\` with caption \`look at this\` → \`load-buffer -b <buf> -\`, \`paste-buffer -b <buf> -t %0 -d -p\`, \`send-keys -t %0 -l -- look at this\`, \`send-keys -t %0 Enter\`, and the buffer content is exactly \`/host/img.png\`.
- The same path with an empty caption → the three calls without the \`-l\` one.
- Empty path with \`ls -la\` → the same calls as the whole-message path, with no buffer call.
- Preview of \`/host/preview.png\` → exactly the two buffer calls, buffer content exactly the path.
- After preview with caption \`already previewed caption\` → \`send-keys -t %0 -l -- already previewed caption\` then \`send-keys -t %0 Enter\`, no buffer call; with remaining 0 it finishes well under 1 s; with remaining 400 ms it takes at least 400 ms and less than 2 s.
- Into a real \`cat\` pane, path \`/fake/ATTACH_PATH_9.png\` and caption \`ATTACH_CAPTION_9\` both appear in the stream.
- On a killed pane: pane-not-found.

**Primary witness**: the nine cases of inject_attachment_test.go (argv order with and without caption, empty path equal to the whole-message path, real \`cat\` pane, killed pane, preview paste, after-preview without paste, zero and 400 ms remaining), all GREEN in both ledger runs. Whether a real Claude Code pane inlines the path as an image is not provable by these tests.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- \`attach_preview\` {\`ref\`, \`path\`}：在发送之前预先粘贴路径。
- 带非空 \`attachment_path\` 与可选说明文字 \`text\` 的 \`input\`：提交图片消息。服务器若持有同一引用、同一路径的预贴记录，走"预贴之后"，否则走完整粘贴。

**状态与分支**
- 预贴：存在性检查，然后 \`load-buffer -b tb-<pid>-<seq> -\`，标准输入恰好是路径，然后 \`paste-buffer -b <buf> -t <pane> -d -p\`。没有 \`send-keys\`，没有等待，不清除面板中已有的任何内容。
- 完整粘贴：存在性检查；按上面的方式单独粘贴路径；若说明文字（去掉 CR）非空，执行 \`send-keys -t <pane> -l -- <caption>\`；等待 2 秒；一次 \`send-keys -t <pane> Enter\`。
- 预贴之后：存在性检查；完全不调用缓冲；说明文字非空时键入；只等待 2 秒沉降窗口的剩余部分（为零或为负时不等待）；一次回车。
- \`attachment_path\` 为空：tmux 调用与整条消息路径完全相同。
- 说明文字为空：不做任何 \`-l\` 调用。

**边界约束**
- 路径与说明文字绝不共用同一次粘贴。
- 粘贴沉降延迟为 2 秒；预贴之后的等待绝不被提升为完整延迟。
- 已不存在的面板在任何粘贴之前就被存在性检查拒绝。

**预期输出与拒收条件**
- 路径 \`/host/img.png\` 加说明 \`look at this\` → \`load-buffer -b <buf> -\`、\`paste-buffer -b <buf> -t %0 -d -p\`、\`send-keys -t %0 -l -- look at this\`、\`send-keys -t %0 Enter\`，缓冲内容恰好是 \`/host/img.png\`。
- 同一路径、说明为空 → 只有三次调用，没有 \`-l\` 那一次。
- 路径为空、文本为 \`ls -la\` → 与整条消息路径相同的调用，不调用缓冲。
- 预贴 \`/host/preview.png\` → 恰好两次缓冲调用，缓冲内容恰好是路径。
- 预贴之后、说明为 \`already previewed caption\` → \`send-keys -t %0 -l -- already previewed caption\`，然后 \`send-keys -t %0 Enter\`，不调用缓冲；剩余为 0 时远少于 1 秒完成；剩余 400 毫秒时至少耗时 400 毫秒且少于 2 秒。
- 向真实 \`cat\` 面板送入路径 \`/fake/ATTACH_PATH_9.png\` 与说明 \`ATTACH_CAPTION_9\`，两者都出现在流中。
- 面板已被杀掉：面板不存在。

**主见证**：inject_attachment_test.go 的九个用例（带与不带说明的调用顺序、空路径等同整条消息路径、真实 \`cat\` 面板、已被杀掉的面板、预贴、预贴之后不再粘贴、剩余为零与 400 毫秒），两次账本运行均为绿。真实 Claude Code 面板是否把路径内联成图片，这些测试无法证明。`,
  },
  scripts: [t0],
} satisfies L2;
