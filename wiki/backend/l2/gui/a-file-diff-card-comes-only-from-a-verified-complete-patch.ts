import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';
import t0 from '@repo/server/internal/cursorprovider/surface_test.go';
import t1 from '@repo/server/internal/cursorprovider/mapper_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-file-diff-card-comes-only-from-a-verified-complete-patch.md',
  title: {
    en: 'A FileDiffCard comes only from a verified complete unified patch whose paths and line counts check out; anything else stays a read-only fallback',
    zh: 'FileDiffCard 只来自路径与行数都核对无误的、已验证的完整统一差异补丁；其他一律保持为只读降级',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only, and at f41ed2682 the trusted-patch entry has no caller outside its tests. Generic ACP diff fragments in tool content are the tool-card contract.

**Trigger / Input**
- A complete unified patch handed to the trusted-patch mapping by a host that has already verified its provenance.

**State / Branches**
- The disclosure policy is asked with provider type "cursor.verified_diff"; a denial is the disclosure error. A patch above 64 MiB is the resource-budget error.
- File headers: a "--- " line followed by a "+++ " line; an "a/" or "b/" prefix is stripped, anything after a tab is ignored, "/dev/null" means absent. Status: added (old absent), deleted (new absent, path from the old side), renamed (paths differ, old_path set), else modified.
- Paths must be safe relative paths: non-empty, at most 1024 characters, not starting with "/", no backslash, no drive letter, no control character, and no empty, "." or ".." segment.
- Hunk header "@@ -a[,b] +c[,d] @@" (a missing count means 1). A zero start with a non-zero count, an added file with a non-zero old count, or a deleted file with a non-zero new count is invalid. Body lines are context " ", remove "-" or add "+"; the counted lines must match the header exactly. "\\ No newline at end of file" is skipped; a CR inside a body line is content.
- Git extended headers (diff --git, index, old/new mode, new/deleted file mode, similarity index, rename from/to) and blank lines between files are ignored; any other line, invalid UTF-8, or no file at all makes the patch invalid.
- Invalid patch: FallbackRawCard with provider_type "cursor.diff" and reason "invalid". A card above 1 MiB: the same fallback with reason "oversized".

**Boundary Rules**
- Preview limits: 64 files, 20 hunks per file, 200 lines per hunk and 2048 characters per line; a hunk or file beyond them is left out and truncated becomes true. The complete patch is always archived as diff_resource (media type "text/x-diff") and as raw_resource.
- Coordinates and counts are copied from the headers, never computed or guessed; no host file is read and nothing is applied.

**Expected Output / Refusal**
- "--- a/src/a.go / +++ b/src/a.go / @@ -10,2 +10,2 @@" with one context, one removed and one added line: a FileDiffCard whose first hunk has old_start 10, new_start 10, old_lines 2, new_lines 2 and 3 lines.
- The same patch with the path "../outside", or with the header "-10,3": a FallbackRawCard.
- A hunk "@@ -1,201 +1,201 @@" with 201 context lines: truncated true, diff_resource present, and no hunk in the preview.
- An ordinary tool update whose content is a diff block never yields a FileDiffCard.

**Primary witness**: TestVerifiedPatchCoordinatesAndUnsafeFallback and TestGenericDiffCannotForgeStructuredPatch, both GREEN in both ledger runs. No case covers renamed, added or deleted files, the extended headers, or the 64-file and 20-hunk limits.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层，而且在 f41ed2682 上可信补丁入口除测试外没有调用方。工具内容中的通用 ACP 差异片段属于工具卡片契约。

**触发与输入**
- 已经核实来源的主机交给可信补丁映射的一份完整统一差异补丁。

**状态与分支**
- 以提供者类型 "cursor.verified_diff" 询问披露策略；拒绝时为披露错误。超过 64 MiB 的补丁为资源预算错误。
- 文件头：一行 "--- " 之后紧跟一行 "+++ "；去掉 "a/" 或 "b/" 前缀，忽略制表符之后的内容，"/dev/null" 表示不存在。状态：added（旧侧不存在）、deleted（新侧不存在，路径取旧侧）、renamed（两侧路径不同，设置 old_path），否则为 modified。
- 路径必须是安全的相对路径：非空、最多 1024 个字符、不以 "/" 开头、没有反斜杠、没有盘符、没有控制字符，且没有空段、"." 段或 ".." 段。
- 块头为 "@@ -a[,b] +c[,d] @@"（缺省行数表示 1）。起始为 0 而行数非 0、新增文件的旧行数非 0、删除文件的新行数非 0，都是非法的。正文行为上下文 " "、删除 "-" 或新增 "+"；计数必须与块头完全一致。跳过 "\\ No newline at end of file"；正文行内的 CR 属于内容。
- 忽略 Git 扩展头（diff --git、index、old/new mode、new/deleted file mode、similarity index、rename from/to）与文件之间的空行；其他任何行、非法 UTF-8 或一个文件都没有，都使补丁非法。
- 非法补丁：provider_type 为 "cursor.diff"、原因为 "invalid" 的 FallbackRawCard。卡片超过 1 MiB：同样的降级卡片，原因为 "oversized"。

**边界约束**
- 预览上限：64 个文件、每个文件 20 个块、每块 200 行、每行 2048 个字符；超出的块或文件不进入预览，truncated 变为 true。完整补丁总会以 diff_resource（媒体类型 "text/x-diff"）和 raw_resource 归档。
- 坐标与行数照抄块头，从不计算或猜测；不读取主机文件，也不应用补丁。

**预期输出与拒收条件**
- "--- a/src/a.go / +++ b/src/a.go / @@ -10,2 +10,2 @@" 加一行上下文、一行删除、一行新增：一张 FileDiffCard，第一个块 old_start 为 10、new_start 为 10、old_lines 为 2、new_lines 为 2，共 3 行。
- 同一补丁把路径改成 "../outside"，或把块头改成 "-10,3"：一张 FallbackRawCard。
- 块 "@@ -1,201 +1,201 @@" 带 201 行上下文：truncated 为 true，带 diff_resource，预览中没有任何块。
- 内容为差异块的普通工具更新绝不产生 FileDiffCard。

**主见证**：TestVerifiedPatchCoordinatesAndUnsafeFallback 与 TestGenericDiffCannotForgeStructuredPatch，两次账本运行中均为绿。没有用例覆盖重命名、新增或删除文件、扩展头，以及 64 个文件与 20 个块的上限。`,
  },
  scripts: [t0, t1],
} satisfies L2;
