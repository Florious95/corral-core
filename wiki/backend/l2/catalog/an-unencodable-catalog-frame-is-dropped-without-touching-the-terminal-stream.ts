import parent from '@native/backend/l1/catalog/the-phone-receives-a-live-workspace-list';
import scenario from '@native/backend/e2e/e2e-catalog-a-stuck-or-broken-catalog-never-blocks-the-terminal';
import t0 from '@repo/server/internal/api/catalog_invalid_metadata_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/an-unencodable-catalog-frame-is-dropped-without-touching-the-terminal-stream.md',
  title: {
    en: 'An unencodable catalog frame is dropped whole and retires only its own admission, while the connection and its terminal stream continue',
    zh: '无法编码的目录帧被整帧丢弃，只撤销它自己的准入，连接与终端流照常继续',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A catalog rebuild from a model that contains a workspace with an empty directory, or a pane with an empty directory inside a valid workspace (a custom discovery source can produce either).
- A catalog frame (\`listing\`, \`list_delta\`, \`level2_frame\` or \`error\`) that fails protocol validation when encoded, for example a workspace with an empty \`cwd\`, a session with \`rows\` or \`cols\` 0, or \`working_count\` outside 0…\`session_count\`.

**State / Branches**
- Rebuild: such workspaces and panes are skipped; they get no session ref, and the listing built from the catalog encodes.
- Encoding failure: the frame is not sent and \`catalog: marshal failed\` is logged. If the frame answered a list admission, that admission alone is retired, i.e. removed from the connection's and the global outstanding counts, so its deadline can no longer terminate the connection. A frame with no admission (a background delta or a second-level frame) is simply dropped.

**Boundary Rules**
- The whole frame is dropped, not only the invalid record.
- Admissions are told apart by the server's admission identity, not by \`req_id\`: another admission with the same \`req_id\` on the same connection stays outstanding and is answered.
- The WebSocket stays open; subscriptions, snapshots, deltas and input acknowledgements continue.

**Expected Output / Refusal**
- A model with /ws/a (two panes) plus an unknown-directory pane, both as a workspace of its own and inside /ws/a: the listing has one workspace, /ws/a, with session_count 2; the unknown pane has no catalog entry; the listing encodes.
- Two outstanding admissions with req_id 71 on one connection: after an invalid listing for the first, the outstanding counts drop from 2 to 1 (connection and global); crossing the first admission's deadline does not close the connection; a valid listing for the second arrives with req_id 71.
- On a connection mirroring a real tmux pane, an invalid background listing is dropped and the next input (req_id 82) is still acknowledged ok with its echo in the mirror.

**Primary witness**: TestSessionCatalogSkipsUnknownWorkspaceCWD, TestCatalogMarshalFailureRetiresOnlyInvalidAdmission and TestCatalogMarshalFailurePreservesTerminalStream (real tmux pane), all GREEN in both ledger runs; added at f41ed2682 and failing on the parent commit's code (ledger discrimination check).`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 用一个模型重建目录，模型中含目录为空的工作区，或在有效工作区内含目录为空的面板（自定义发现源可以产生这两种情况）。
- 一帧在编码时未通过协议校验的目录帧（\`listing\`、\`list_delta\`、\`level2_frame\` 或 \`error\`），例如 \`cwd\` 为空的工作区、\`rows\` 或 \`cols\` 为 0 的会话，或 \`working_count\` 不在 0…\`session_count\` 范围内。

**状态与分支**
- 重建：跳过这类工作区与面板；它们没有会话 ref，由目录构建的列表可以编码。
- 编码失败：不发送该帧，并记录 \`catalog: marshal failed\`。若该帧答复的是一次列表准入，则只撤销这一次准入，即从连接与全局的未完成计数中移除，使其期限再也不能终止该连接。没有准入的帧（后台增量或二级帧）直接丢弃。

**边界约束**
- 丢弃的是整帧，而不只是无效的那条记录。
- 准入按服务器分配的准入身份区分，而不是按 \`req_id\`：同一连接上 \`req_id\` 相同的另一个准入仍未完成，并会得到答复。
- WebSocket 保持打开；订阅、快照、增量与输入确认照常继续。

**预期输出与拒收条件**
- 模型含 /ws/a（两个面板），另有一个未知目录面板，既作为单独的工作区、也出现在 /ws/a 中：列表只有一个工作区 /ws/a，session_count 为 2；未知面板没有目录条目；列表可以编码。
- 同一连接上两个 req_id 为 71 的未完成准入：第一个收到无效列表后，未完成计数（连接与全局）从 2 降为 1；越过第一个准入的期限不会关闭连接；第二个收到 req_id 为 71 的有效列表。
- 在镜像真实 tmux 面板的连接上，一份无效的后台列表被丢弃，下一次输入（req_id 82）仍得到 ok 确认，其回显出现在镜像中。

**主见证**：TestSessionCatalogSkipsUnknownWorkspaceCWD、TestCatalogMarshalFailureRetiresOnlyInvalidAdmission 与 TestCatalogMarshalFailurePreservesTerminalStream（真实 tmux 面板），两次账本运行均为绿；它们在 f41ed2682 引入，并在父提交的代码上失败（账本区分性检查）。`,
  },
  scripts: [t0],
} satisfies L2;
