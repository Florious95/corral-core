import parent from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import scenario from '@native/backend/e2e/e2e-catalog-only-agents-identified-by-the-accepted-probe-are-listed';
import t0 from '@repo/server/internal/nodeprobe/manifest_test.go';
import t1 from '@repo/server/internal/nodeprobe/accepted_integration_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-accepted-probe-binary-and-corpora-are-pinned-by-size-and-checksum.md',
  title: {
    en: 'The daemon uses the host probe only when its binary and both corpora match the embedded manifest, and refuses to start otherwise',
    zh: '只有当主机探针的二进制与两份语料都与内嵌清单一致时守护进程才使用它，否则拒绝启动',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Daemon startup calls \`ResolveCapability()\` with the embedded manifest and: the binary from \`AGENTMIRROR_NODEPROBE_BIN\`, else \`nodeprobe\` on \`PATH\`, else the manifest path \`/Users/alauda/.local/bin/nodeprobe\`; the corpora from \`NODEPROBE_FIXTURES\` and \`NODEPROBE_PROVIDERS\`, else \`tools/nodeprobe/fixtures/titles.tsv\` and \`tools/nodeprobe/fixtures/providers.tsv\` under the repository root found by walking up at most 12 directories; the Pi extension from \`AGENTMIRROR_NODEPROBE_PI_EXTENSION\`, else \`~/.pi/agent/extensions/nodeprobe-pi-activity.js\`.

**State / Branches**
- The platform must be \`darwin/arm64\`. The binary must be a regular file of 880960 bytes with SHA-256 \`0b63b60c9f8e33d626699779fe29f0520d42b66a20f0cef9ddb62af47f9452ea\`. The manifest must list exactly two corpora, with paths \`tools/nodeprobe/fixtures/titles.tsv\` and \`tools/nodeprobe/fixtures/providers.tsv\` only, matching SHA-256 \`cff45d25492fdfe9689330c630c80bad20a1f27243e5aae1d93bc57de0a22b58\` and \`66607ab304562ab7f114bf9593129c9cc788779abda8205abbafdc5144d5d486\`.
- Any failure: an error; the daemon logs \`accepted nodeprobe capability unavailable; refusing startup\` and exits with code 1.
- Pi extension absent or not matching (3572 bytes, SHA-256 \`51ffcad3f68ac22330d98ba0240b81f41b210939709a91637c917e1555494c27\`): not fatal; the daemon logs the fault and Pi status follows the probe's own unknown/abnormal output.
- Success: the daemon logs \`accepted nodeprobe capability verified\` with the binary and corpus paths and samples through that binary.

**Boundary Rules**
- The manifest pins source commit \`23f2345da605d66cf85cefc9bd4b8d972d6bfb4c\` and tree \`a6f16f70cf5df927b744affc1414bc1f1e5689d7\`.
- Paths are made absolute before they are checked, and the checks follow symlinks to the target file.
- There is no fallback to an unverified probe and no start without a probe.

**Expected Output / Refusal**
- The embedded manifest decodes to exactly the values above.
- On darwin/arm64 with the accepted binary installed and a fake \`tmux\` first on \`PATH\` printing one row, a sample of \`<tmp>/tmux-accepted/default\` returns schema_version 1, that socket and one node whose provider is unknown and whose activity equals its state.

**Primary witness**: TestAcceptedManifestPinsNSourceAndArtifacts and TestAcceptedInstalledBinaryOnIsolatedFakeSocket (host-dependent: the installed binary matched the manifest in the ledger runs), both GREEN in both ledger runs. **Unwitnessed**: every refusal branch (platform, size, checksum, corpus count, corpus path, corpus checksum) and the daemon's exit code 1; no case drives a mismatch.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 守护进程启动时调用 \`ResolveCapability()\`，输入为内嵌清单以及：二进制取 \`AGENTMIRROR_NODEPROBE_BIN\`，否则取 \`PATH\` 上的 \`nodeprobe\`，否则取清单路径 \`/Users/alauda/.local/bin/nodeprobe\`；语料取 \`NODEPROBE_FIXTURES\` 与 \`NODEPROBE_PROVIDERS\`，否则取仓库根下的 \`tools/nodeprobe/fixtures/titles.tsv\` 与 \`tools/nodeprobe/fixtures/providers.tsv\`（向上最多查找 12 级目录定位仓库根）；Pi 扩展取 \`AGENTMIRROR_NODEPROBE_PI_EXTENSION\`，否则取 \`~/.pi/agent/extensions/nodeprobe-pi-activity.js\`。

**状态与分支**
- 平台必须是 \`darwin/arm64\`。二进制必须是 880960 字节、SHA-256 为 \`0b63b60c9f8e33d626699779fe29f0520d42b66a20f0cef9ddb62af47f9452ea\` 的普通文件。清单必须恰好列出两份语料，路径只能是 \`tools/nodeprobe/fixtures/titles.tsv\` 与 \`tools/nodeprobe/fixtures/providers.tsv\`，SHA-256 分别为 \`cff45d25492fdfe9689330c630c80bad20a1f27243e5aae1d93bc57de0a22b58\` 与 \`66607ab304562ab7f114bf9593129c9cc788779abda8205abbafdc5144d5d486\`。
- 任何一项不满足：返回错误；守护进程记录 \`accepted nodeprobe capability unavailable; refusing startup\` 并以退出码 1 退出。
- Pi 扩展缺失或不符（3572 字节，SHA-256 \`51ffcad3f68ac22330d98ba0240b81f41b210939709a91637c917e1555494c27\`）：不致命；守护进程记录该故障，Pi 状态按探针自身的 unknown/abnormal 输出。
- 成功：守护进程记录 \`accepted nodeprobe capability verified\` 以及二进制与语料路径，并通过该二进制采样。

**边界约束**
- 清单钉住源提交 \`23f2345da605d66cf85cefc9bd4b8d972d6bfb4c\` 与树 \`a6f16f70cf5df927b744affc1414bc1f1e5689d7\`。
- 检查前路径先转为绝对路径，检查跟随符号链接到目标文件。
- 不会退回到未经校验的探针，也不会在没有探针的情况下启动。

**预期输出与拒收条件**
- 内嵌清单解码后恰好是上述各值。
- 在装有认可二进制的 darwin/arm64 上，\`PATH\` 首位放一个只输出一行的假 \`tmux\`，对 \`<tmp>/tmux-accepted/default\` 采样返回 schema_version 1、该 socket，以及一个 provider 为 unknown、activity 等于 state 的节点。

**主见证**：TestAcceptedManifestPinsNSourceAndArtifacts 与 TestAcceptedInstalledBinaryOnIsolatedFakeSocket（依赖宿主：账本运行时已安装的二进制与清单一致），两次账本运行均为绿。**无见证**：所有拒收分支（平台、大小、校验和、语料数量、语料路径、语料校验和）以及守护进程的退出码 1；没有任何用例驱动不匹配的情况。`,
  },
  scripts: [t0, t1],
} satisfies L2;
