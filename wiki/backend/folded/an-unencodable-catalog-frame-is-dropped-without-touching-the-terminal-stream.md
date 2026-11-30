# 无法编码的目录帧被丢弃而不影响终端流 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 元数据无效不是传输背压：一帧目录答复因协议校验失败而无法编码时，只撤销它所对应的那一次列表准入，不关闭 WebSocket。否则这次准入的 35 秒期限到点后会以 catalog_timeout 杀掉同一连接上的终端镜像与输入。
2. 准入按服务端分配的准入身份记账，而不是按可复用的 req_id：同一连接上 req_id 相同的另一个准入不受影响。
3. 防线前移：目录重建时直接跳过 cwd 为空的工作区与面板，使列表本身不会因为未知目录而无法编码；丢弃整帧只是最后一道保护。

## 代码对照 / Contradictions

- L1 声称“无法编码的工作区记录只从那一次答复中丢弃”：wiki/backend/l1/catalog/the-phone-receives-a-live-workspace-list.ts:15。代码：编码失败时整帧（整个 listing、list_delta 或 level2_frame）都不发送，仅撤销该帧对应的准入，server/internal/api/ws_conn.go:1186-1196 @f41ed2682；协议校验中任一工作区或会话无效即令整帧无效，server/internal/protocol/validate.go:175-193、:230-245。分类：WEAKER（丢失的是整次答复，而不只是那条记录）。连接与终端流确实不受影响，这一半 MET。
- 目录重建跳过空 cwd：server/internal/api/session.go:108、:113；与黄金 L2 的折叠附件一致。

## 谱系 / Lineage

- f41ed2682（2026-11-29）“keep unknown-cwd panes from disrupting terminal websockets”引入本文件三个用例；账本中三者两次运行均为绿，且在父提交代码上编译后失败，说明它们见证的正是这次改动。
