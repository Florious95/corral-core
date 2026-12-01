# 每个控制帧都是带版本的信封并在两个方向上校验 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 前向兼容只放宽在字段层：未知的信封字段和负载字段一律忽略，未知的 `type` 一律拒绝。新增帧类型或可选字段不用升版本，删改字段才需要。
2. 编码前先校验：非法帧在发送方就被拒绝，不会上线。服务端发送路径上编码失败的帧只记日志并丢弃，不会给客户端发一个半成品。
3. 解码按 `type` 映射到具体负载类型，只覆盖客户端能发或服务端能发的帧。`pane_mode_changed` 故意不在解码表里，所以客户端发它会被当成未知类型；HTTP 上传的响应体也不是帧。

## 代码对照 / Contradictions

- 主张：docs/protocol.md:149-164 的帧类型表列出 14 种帧。代码：server/internal/protocol/frametype.go@f41ed2682 声明 30 种，server/internal/protocol/conversation.go 另声明 8 种，解码表 server/internal/protocol/json.go:81-158 收录除 `pane_mode_changed` 外的全部 37 种。文档表缺少创建 agent、关闭会话、在场状态、二级列表、浮层、通知、会话对话等帧。分类：NUMBER。
- 主张：docs/protocol.md:326-332 写状态是五值闭集 working/idle/blocked/done/unknown，:398 列出参考实现文件 server/internal/protocol/state.go。代码：protocol 包中没有 state.go，也没有五值状态类型；会话的 activity 闭集只有 working、idle、unknown（server/internal/protocol/validate.go 中会话校验）。e2e/harness 正是因为仍引用已删除的状态常量而无法编译。分类：ABSENT（文件）与 STALE-BEHAVIOR（五值）。
- 主张：server/docs/contracts/schemas/wire.schema.json:11-46 定义的 WebSocket 消息含 34 种 type，信封必填 `id`、`reply_to`、`connection_epoch`（:68-75），并且禁止额外字段（:76）。代码：v1 信封只有 `v`、`type`、`payload`，忽略额外字段（server/internal/protocol/frames.go:11-21、json.go:60-63）；34 种 type 中只有 `error`、`input_ack`、`presence_update`、`notification` 四个名字在 v1 中存在，其余 30 种不存在。server/docs/README.md:5 自己声明该规范包是设计交付，不是已实现的声明，所以这里记为设计与现状的差距，不算代码缺陷。分类：ABSENT。
- 与代码一致（MET）的主张：server/internal/protocol/doc.go:18-21 的「每个 JSON 帧带 v、未知 type 是错误、未知字段被忽略」；docs/protocol.md:43 的「未知 type 是错误、未知 JSON 字段被忽略」；docs/protocol.md:167 的「payload 可省略，此时按零值校验」。

## 谱系 / Lineage

- 信封编解码在 9b80d4f0f（2026-09-28，单仓导入提交）之前就已存在；之后的每个功能提交只追加帧类型和解码分支，没有改动信封。
- 见证：json_test.go 中的 TestControlFramesRoundTrip、TestMarshalEnvelopeShape、TestMarshalValidatesFirst、TestUnmarshalRedPaths、TestUnmarshalIgnoresUnknownFields、TestUnmarshalWithNoPayload、TestUploadRespIsNotAFrame、TestPaneModeChangedIsServerToClientOnly 与 TestPaneModeChangedMarshal 在两次账本运行中均为绿。
