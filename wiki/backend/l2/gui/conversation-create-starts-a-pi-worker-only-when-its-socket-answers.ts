import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-chats-with-a-managed-pi-agent-and-resumes-after-a-drop';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'conversation_create opens a Pi worker window beside the anchor and reports success only when the worker answers on its socket',
    zh: 'conversation_create 在锚点旁打开 Pi 工作进程窗口，只有工作进程在其 socket 上应答后才报告成功',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Tentative: no case at f41ed2682 sends conversation_create or calls the structured launch, so nothing below has run.

**Trigger / Input**
- \`conversation_create {req_id, workspace, anchor_ref, provider, name}\` on a connection that negotiated \`conversation_v1\`; frame validation requires req_id of at least 1.
- The daemon's agent launchers, its GUI directory and the current catalog entry of the anchor ref.

**State / Branches**
- Empty workspace, provider or anchor ref, or a name the create path refuses: reason \`invalid_field\`.
- No launcher for the provider, a provider other than "pi", or no GUI directory: \`provider_unavailable\`.
- The anchor ref is not in the catalog, its working directory differs from workspace, or its tmux socket or session is unknown: \`target_not_found\`.
- Otherwise a new window named after the agent opens in the anchor's tmux session and working directory, running \`<daemon executable> gui-worker <GUI dir> <name>\` instead of the provider's TUI; the pane option that remembers its working directory is set (failure kills the pane, \`launch_failed\`); the worker must answer a probe hello within 5 s (failure kills the pane, \`launch_failed\`). A window that cannot be created is also \`launch_failed\`.
- Success wakes the catalog scan and answers with the new ref.

**Boundary Rules**
- The answer carries the create path's controlled vocabulary only: invalid_field, provider_unavailable, target_not_found, launch_failed; no command output or environment detail.
- conversation_create carries no bypass flag, so unsupported_bypass cannot occur here.
- The ref is "<tmux socket>" + U+001F + "<new pane id>".

**Expected Output / Refusal**
- \`conversation_created {req_id, ok:true, ref, name}\` on success; \`conversation_created {req_id, ok:false, reason}\` otherwise. A created frame never carries both a ref and a reason.

**Evidence outside the native graph**: none. The plain create_agent path is guarded by its own contract; the structured branch it shares has no unit or journey witness in the ledger.`,
    zh: `细化 ${parent}，回答 ${scenario}。

待定：在 f41ed2682 上没有任何用例发送 conversation_create 或调用结构化启动，以下内容都未经运行。

**触发与输入**
- 在已协商 \`conversation_v1\` 的连接上发送 \`conversation_create {req_id, workspace, anchor_ref, provider, name}\`；帧校验要求 req_id 至少为 1。
- 守护进程的代理启动器、其 GUI 目录，以及锚点 ref 当前的目录条目。

**状态与分支**
- workspace、provider 或 anchor_ref 为空，或名称被创建路径拒绝：原因 \`invalid_field\`。
- 该 provider 没有启动器、provider 不是 "pi"，或没有 GUI 目录：\`provider_unavailable\`。
- 锚点 ref 不在目录中、其工作目录与 workspace 不同，或其 tmux socket、会话未知：\`target_not_found\`。
- 否则在锚点所在的 tmux 会话与工作目录中打开一个以代理命名的新窗口，运行 \`<守护进程可执行文件> gui-worker <GUI 目录> <名称>\` 而不是提供者的终端界面；设置记住工作目录的面板选项（失败则杀掉面板，\`launch_failed\`）；工作进程必须在 5 秒内应答探测 hello（失败则杀掉面板，\`launch_failed\`）。无法创建窗口同样是 \`launch_failed\`。
- 成功后唤醒目录扫描，并以新 ref 答复。

**边界约束**
- 答复只使用创建路径的受控词表：invalid_field、provider_unavailable、target_not_found、launch_failed；不暴露命令输出或环境细节。
- conversation_create 不带 bypass 标记，因此这里不会出现 unsupported_bypass。
- ref 为 "<tmux socket>" + U+001F + "<新面板 id>"。

**预期输出与拒收条件**
- 成功时为 \`conversation_created {req_id, ok:true, ref, name}\`；否则为 \`conversation_created {req_id, ok:false, reason}\`。created 帧绝不同时携带 ref 与 reason。

**原生图谱之外的证据**：无。普通 create_agent 路径由它自己的契约守护；它共享的结构化分支在账本中没有任何单元或旅程见证。`,
  },
} satisfies L2;
