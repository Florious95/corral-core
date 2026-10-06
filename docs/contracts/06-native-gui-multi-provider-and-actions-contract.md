# 06 - 原生 GUI 多 Provider 运维、产物导出与多端契约规范 (Multi-Provider Operations & Artifacts Contract)

> **版本**：`20261006.provider-ops-v1`  
> **受众**：Android、iOS（远控-ios）、Desktop 与服务端协同研发团队  
> **基线**：Commit `07d4b744b41e26f0a225348a80c26876285afdfb`（PR #60）  
> **目标**：为各端（尤其是 iOS 客户端后续实现原生 GUI 会话与扩展能力）提供统一、确定、无歧义的协议规范与端侧行为准则。

---

## 1. 统一右上角三点菜单（Overflow Hub）规范

在 Native GUI 对话界面中，AppBar 彻底取消独立的文本动作按钮（如“历史”），收敛为统一的右上角三点溢出菜单（`⋮`）。菜单项按以下语义 Action 序位动态渲染：

| Action ID | 排序 | 语义组 | 触发操作 / 呈现载体 | 适用 Provider |
|---|---:|---|---|---|
| `session.history` | 0 | 浏览 | 打开「历史会话」卡片式 BottomSheet | Pi, Grok |
| `context.compact` | 10 | 运维 | 打开「精细上下文压缩」Sheet | Pi (支持指令), Grok |
| `session.new` | 20 | 运维 | 确认后新建当前工作区纯净会话 | Pi, Grok |
| `session.export` | 30 | 产物 | 生成并下载导出文档，唤起系统分享 | Pi (HTML), Grok (MD) |
| `usage.details` | 40 | 观察 | 打开「用量与上下文看板」Sheet | Pi (Tokens/Cost), Grok (Context/Turn) |
| `mode.tui` | 90 | 运行 | 同 Pane 平滑切换至经典终端（TUI） | Pi, Grok |

---

## 2. 会话历史枚举与 Resume 契约

### 2.1 请求会话列表
- **Command 帧**：
  ```json
  {"v": 1, "type": "command", "ref": "<pane_ref>", "command": "list_sessions"}
  ```
- **服务端响应**：
  ```json
  {
    "type": "command_result",
    "command": "list_sessions",
    "success": true,
    "sessions": [
      {
        "id": "<opaque_session_id>",
        "title": "修复输入法遮挡问题",
        "first_message": "请帮我看看这个布局问题...",
        "modified_ms": 1791264800000,
        "current": true
      }
    ]
  }
  ```
- **安全与作用域准则**：
  - 客户端绝不接收或传入主机绝对路径；只操作 opaque 的 `sessionId`；
  - 服务端严格隔离当前 Pane 所在的工作区目录，排除 foreign 外部会话。

### 2.2 会话恢复与跳转（Resume）
- **Command 帧**：
  ```json
  {"v": 1, "type": "command", "ref": "<pane_ref>", "command": "resume_session", "session_id": "<opaque_session_id>"}
  ```
- **底层行为**：
  - **Pi**：服务端在同一 PID 内向 Pi 注入 RPC `{"type": "switch_session", "sessionPath": "..."}`；
  - **Grok**：服务端在同一 PID 内向 Grok 注入 ACP `{"method": "session/load", "params": {"sessionId": "...", "cwd": "..."}}`；
- **状态流转**：
  - 服务端向客户端推送 `session_reset` 帧；
  - 客户端清空现有消息，无损重放目标会话的全量消息历史、思考块与工具状态（上限 1500 项，超限给出提示）；
  - 重放完毕后释放输入闸门，允许继续追加对话。

---

## 3. 用量与上下文统计（Usage & Context）

- **Command 帧**：
  ```json
  {"v": 1, "type": "command", "ref": "<pane_ref>", "command": "get_session_stats"}
  ```
- **服务端响应（Pi 示例）**：
  ```json
  {
    "agentProvider": "pi",
    "sessionId": "<id>",
    "tokens": {
      "input": 1016, "output": 228, "cacheRead": 340, "cacheWrite": 452, "total": 2036
    },
    "cost": 0.02036,
    "contextUsage": {
      "tokens": 1916, "contextWindow": 128000, "percent": 1.496875
    }
  }
  ```
- **服务端响应（Grok 示例）**：
  ```json
  {
    "agentProvider": "grok",
    "sessionId": "<id>",
    "source": "native_slash",
    "modelName": "Grok 4.7",
    "turnCount": 2,
    "contextUsage": {
      "tokens": 38865, "contextWindow": 256000, "percent": 15.181640625
    }
  }
  ```
- **UI 展现准则**：
  - 未报告的字段（如 Grok 缺失累计金额）客户端必须诚实显示 `—`，严禁伪造 `$0` 或凭空估算。

---

## 4. 产物导出与系统分享契约 (Artifacts Export & Download)

### 4.1 端点定义
```http
GET /artifacts/{urlencoded_session_id}/export?ref={urlencoded_pane_ref}
Authorization: Bearer <paired_token>
```

### 4.2 响应规格
- **Content-Type**：
  * Pi: `text/html; charset=utf-8`（包含完整分支树、样式与脚本的独立单文件 HTML，约 200~500KB）；
  * Grok: `text/markdown; charset=utf-8`（标准会话 Markdown 文档）；
- **响应头**：
  `Content-Disposition: attachment; filename="pi-session-<id>.html"`
- **安全约束**：
  - 必须校验 Bearer Token 与当前已配对的主机会话；
  - 严格校验 `session_id` 归属于请求的 `ref`，跨会话或伪造 ID 严格返回 `409 Conflict`；
  - 限制产物文件大小上限为 64 MiB，防止资源耗尽。

### 4.3 移动端（iOS / Android）系统分享集成
1. 客户端通过已鉴权的 HTTP 管道下载产物至应用沙盒私有缓存；
2. **Android 端**：通过 `FileProvider` 生成内容 URI，调用 `Intent(Intent.ACTION_SEND)` 唤起系统分享面板；
3. **iOS 端**：将临时文件 URL 传入 `UIActivityViewController`，让用户一键隔空投送、存储至“文件”App、或直接在 Safari 中打开！

---

## 5. 滑动防积压背压契约 (Touch Drag Backpressure)

为避免高频滑动（60~120Hz）打爆 Core / tmux 导致松手后产生数十秒延迟回放，所有客户端触控层必须严格遵守：
1. **Latest-Wins 单槽合并**：连续的 Motion 移动事件只保留一个最新物理坐标，后到覆盖前到；
2. **`input_ack` 单在途背压闸门**：上一个 input 坐标发送后，未收到服务端的 `input_ack` 前，严禁下发新 motion；
3. **DOWN / UP 严格保序屏障**：在发出 `UP` 松手前，必须立即强制刷新发送单槽中积累的最新 Motion，随后再发送 `UP`，确保松手锚点精准送达。
