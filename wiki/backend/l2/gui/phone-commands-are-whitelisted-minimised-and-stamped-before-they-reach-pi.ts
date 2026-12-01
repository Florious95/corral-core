import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-chats-with-a-managed-pi-agent-and-resumes-after-a-drop';
import t0 from '@repo/server/internal/api/conversation_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Phone commands are whitelisted, minimised and stamped with their correlation id before they reach Pi, and a refused command is answered as a failed response',
    zh: '手机命令在到达 Pi 之前经过白名单、字段精简并盖上关联 id，被拒的命令以失败的 response 答复',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

This contract covers conversation_command only; subscribing and stream endings are the subscription contract.

**Trigger / Input**
- \`conversation_command {ref, id, command}\` on a connection that negotiated \`conversation_v1\`. Frame validation requires a non-empty ref, an id of 1..64 bytes and a command that is a JSON object; a frame failing it never reaches the handler.
- The daemon's maximum input bytes and maximum upload bytes, and its upload directory.

**State / Branches**
- Forwarded with all their fields: \`prompt\`, \`steer\`, \`follow_up\`, \`abort\`, \`clear_queue\`, \`compact\`, \`new_session\`, \`get_state\`, \`get_commands\`, \`get_available_models\`, \`get_available_thinking_levels\`.
- \`set_model\`: \`provider\` and \`modelId\` must be strings of 1..128 bytes with no byte at or below space and no 0x7f; only \`type\`, \`provider\`, \`modelId\` are forwarded. Else "model is missing or malformed".
- \`switch_mode\`: \`mode\` must be "tui" or "rpc" (else "mode is not supported"); \`force\`, when present, must be a boolean (else "force must be a boolean"); only \`type\`, \`mode\` and \`force\` (default false) are forwarded.
- \`set_thinking_level\`: \`level\` one of off, minimal, low, medium, high, xhigh, max (else "thinking level is not supported"); only \`type\` and \`level\` are forwarded.
- Any other type: "command is not available from the phone". Not a JSON object: "command must be a JSON object".
- \`prompt\`, \`steer\`, \`follow_up\` need a string \`message\` no longer than the maximum input bytes, else "message is missing or too long".
- \`attachment_paths\` (only on those three types, at most 5): each path must resolve, symlinks included, to a file directly inside the upload directory, be at most the maximum upload bytes, and sniff as image/jpeg, image/png, image/gif or image/webp; it is replaced by \`images: [{type:"image", mimeType, data}]\` with base64 data. Reasons: "attachments are not allowed here", "upload directory is unavailable", "attachment is not an uploaded file", "attachment is unreadable", "attachment is too large", "attachments are too large", "only images can be attached".
- After the filter: no subscription for the ref, "conversation is not attached"; an in-place upgrade running, "会话正在原地升级，结果未确认，请稍后重试"; the worker not yet attached or the write failing, "agent did not accept the command"; \`switch_mode\` to a worker whose ready mode is neither empty, "rpc" nor "tui", "工作进程模式不受支持，未转发给 Pi". An empty ready mode takes the legacy-worker path.

**Boundary Rules**
- The client's id is written into the command as \`"id"\`, replacing any id the command carried; the forwarded object is re-encoded with sorted keys and one trailing newline.
- Total attachment bytes are capped at (32 MiB − maximum input − 1024) × 3/4; the encoded command must stay below 32 MiB, else "command is too large".
- Arbitrary host files are never read: a path outside the upload directory is refused before it is opened.

**Expected Output / Refusal**
- Every refusal is one \`conversation_event {ref, event}\` without seq whose event is \`{"type":"response","id":<id>,"command":<type>,"success":false,"error":<reason>}\`; nothing is written to the worker.
- \`{"type":"set_model","provider":"openai-codex","modelId":"gpt-6-luna","baseUrl":"http://evil"}\` with id "c1" is forwarded as \`{"id":"c1","modelId":"gpt-6-luna","provider":"openai-codex","type":"set_model"}\`.
- \`{"type":"switch_mode","mode":"tui","force":true,"argv":["sh"]}\` becomes \`{"force":true,"id":"c1","mode":"tui","type":"switch_mode"}\`; \`{"type":"switch_mode","mode":"rpc"}\` becomes \`{"force":false,"id":"c1","mode":"rpc","type":"switch_mode"}\`.
- \`{"type":"cycle_model"}\` and \`{"type":"bash","command":"rm -rf /"}\` are refused; the second, sent with id "c2", comes back with seq absent, \`"id":"c2"\` and \`"success":false\`.
- \`{"type":"prompt","message":"hello"}\` with id "c1" reaches the worker with id "c1", type "prompt" and message "hello".

**Primary witness**: TestConversationModelCommandsAreValidatedAndMinimal (12 table rows) and TestConversationSubscribeRelaysReplayAndCommands, both GREEN in both ledger runs. No case exercises attachments, the message length limit, the size limit or frame validation of \`conversation_command\`.`,
    zh: `细化 ${parent}，回答 ${scenario}。

本契约只管 conversation_command；订阅与流的结束由订阅契约负责。

**触发与输入**
- 在已协商 \`conversation_v1\` 的连接上发送 \`conversation_command {ref, id, command}\`。帧校验要求 ref 非空、id 为 1..64 字节、command 是 JSON 对象；校验失败的帧不会到达处理函数。
- 守护进程的最大输入字节数、最大上传字节数及其上传目录。

**状态与分支**
- 原样带全部字段转发：\`prompt\`、\`steer\`、\`follow_up\`、\`abort\`、\`clear_queue\`、\`compact\`、\`new_session\`、\`get_state\`、\`get_commands\`、\`get_available_models\`、\`get_available_thinking_levels\`。
- \`set_model\`：\`provider\` 与 \`modelId\` 必须是 1..128 字节、不含小于等于空格的字节且不含 0x7f 的字符串；只转发 \`type\`、\`provider\`、\`modelId\`。否则为 "model is missing or malformed"。
- \`switch_mode\`：\`mode\` 必须是 "tui" 或 "rpc"（否则 "mode is not supported"）；出现 \`force\` 时必须是布尔值（否则 "force must be a boolean"）；只转发 \`type\`、\`mode\` 与 \`force\`（默认 false）。
- \`set_thinking_level\`：\`level\` 取 off、minimal、low、medium、high、xhigh、max 之一（否则 "thinking level is not supported"）；只转发 \`type\` 与 \`level\`。
- 其他任何类型："command is not available from the phone"。不是 JSON 对象："command must be a JSON object"。
- \`prompt\`、\`steer\`、\`follow_up\` 需要字符串 \`message\`，长度不超过最大输入字节数，否则为 "message is missing or too long"。
- \`attachment_paths\`（只允许出现在这三种类型上，最多 5 个）：每个路径在解析符号链接后必须是上传目录下的直接文件，大小不超过最大上传字节数，内容嗅探为 image/jpeg、image/png、image/gif 或 image/webp；它会被替换成 \`images: [{type:"image", mimeType, data}]\`，data 为 base64。原因依次为："attachments are not allowed here"、"upload directory is unavailable"、"attachment is not an uploaded file"、"attachment is unreadable"、"attachment is too large"、"attachments are too large"、"only images can be attached"。
- 通过过滤之后：该 ref 没有订阅，"conversation is not attached"；原地升级在进行，"会话正在原地升级，结果未确认，请稍后重试"；工作进程尚未接上或写入失败，"agent did not accept the command"；对 ready 模式既不为空、也不是 "rpc" 或 "tui" 的工作进程发 \`switch_mode\`，"工作进程模式不受支持，未转发给 Pi"。ready 模式为空时走旧版工作进程路径。

**边界约束**
- 客户端的 id 以 \`"id"\` 写入命令，覆盖命令中原有的 id；转发对象按排序后的键重新编码，并以一个换行结尾。
- 附件总字节数上限为（32 MiB − 最大输入 − 1024）× 3/4；编码后的命令必须小于 32 MiB，否则为 "command is too large"。
- 绝不读取任意主机文件：上传目录之外的路径在打开之前就被拒绝。

**预期输出与拒收条件**
- 每次拒绝都是一条不带 seq 的 \`conversation_event {ref, event}\`，事件为 \`{"type":"response","id":<id>,"command":<类型>,"success":false,"error":<原因>}\`；不向工作进程写入任何内容。
- id 为 "c1" 的 \`{"type":"set_model","provider":"openai-codex","modelId":"gpt-6-luna","baseUrl":"http://evil"}\` 被转发为 \`{"id":"c1","modelId":"gpt-6-luna","provider":"openai-codex","type":"set_model"}\`。
- \`{"type":"switch_mode","mode":"tui","force":true,"argv":["sh"]}\` 变为 \`{"force":true,"id":"c1","mode":"tui","type":"switch_mode"}\`；\`{"type":"switch_mode","mode":"rpc"}\` 变为 \`{"force":false,"id":"c1","mode":"rpc","type":"switch_mode"}\`。
- \`{"type":"cycle_model"}\` 与 \`{"type":"bash","command":"rm -rf /"}\` 被拒绝；后者以 id "c2" 发送，返回的事件不带 seq，含 \`"id":"c2"\` 与 \`"success":false\`。
- id 为 "c1" 的 \`{"type":"prompt","message":"hello"}\` 到达工作进程时 id 为 "c1"、type 为 "prompt"、message 为 "hello"。

**主见证**：TestConversationModelCommandsAreValidatedAndMinimal（表格 12 行）与 TestConversationSubscribeRelaysReplayAndCommands，两次账本运行中均为绿。没有用例覆盖附件、消息长度上限、大小上限或 \`conversation_command\` 的帧校验。`,
  },
  scripts: [t0],
} satisfies L2;
