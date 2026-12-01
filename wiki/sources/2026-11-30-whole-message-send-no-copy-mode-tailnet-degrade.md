# 整条消息发送、禁止复制模式、tailnet 降级运行
（来源：leader 转述，stereo-reconstruct-leader 于 2026-11-30 转达；第 4 行为用户逐字原话，第 6 行起为 leader 对该裁决的拆解，按 leader 原文逐字照录，非用户原话）

整条消息回车换行，按下输入框的发送才发送 禁止复制模式 降级运行

Leader Architecture Breakdown and Intent:
1. Input and Sending Behavior:
   - In the chat/terminal input box, pressing Enter/Return must only insert a newline (\n) for multi-line composition.
   - The message is submitted and sent only when the user explicitly clicks the Send button on the input bar.
   - Server-side expects whole-message delivery; ruling 003 confirmed.
2. Terminal Copy-Mode Prohibition:
   - Prohibit copy-mode in tmux.
   - Confirm ruling 006 as absolute: no tmux copy-mode scrolling.
   - Downgrade/flag any code that enters or relies on copy-mode as defect/drift.
3. Degraded Operation (Tailnet failure policy):
   - When Tailscale/Tailnet fails or drops, server must degrade operation (fallback to local listening) rather than exiting the process.
   - The code's degraded behavior is officially crowned as the intended product requirement; doc claiming exit is updated as stale documentation drift.
