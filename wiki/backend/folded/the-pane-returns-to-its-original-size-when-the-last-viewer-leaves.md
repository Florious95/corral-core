# 最后一个观看者离开时面板回到原始尺寸 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 改面板尺寸是必须的（让 CLI 按手机尺寸自己重画），缺陷只在于「重复进入时算出的几何与第一次不同」。因此原始尺寸是面板级单例：第一个订阅者记录，中间订阅者只计数不改基线，最后一个离开者恢复。
2. 所有退出路线共用一条释放路径：显式退订、连接异常断开、服务端关闭、管道结束、首帧失败。恢复时不用发起连接的上下文（连接可能已取消，tmux 子进程会被立刻杀掉），改用独立的后台上下文。
3. 保留尺寸是显式选择：服务端开关 `--retain-pane-size` / `AGENTMIRROR_RETAIN_PANE_SIZE`，或最后离开的那个订阅在 subscribe 里带 `retain_pane_size: true`。它只跳过恢复，记账照样清零。

## 代码对照 / Contradictions

- docs/host-pane-geometry-accounting.md:69–70 的两条裁定（面板级单例、断连与正常退出同一路径）与代码一致（server/internal/api/pane_geometry.go:57–108、server/internal/api/ws_conn.go:875–893@f41ed2682），MET；同文件 :44–46 描述的「teardown / closeSubscriptions / relay 不恢复」是修复前的历史状态，已过时（STALE-BEHAVIOR，作为历史记录保留在文档中）。
- 测试注释过时：server/internal/api/host_pane_geometry_red_test.go:194 与 :217 写着「当前代码……**应当红**」，文件名也带 `_red`，但这些用例在 f41ed2682 两次账本运行中均为绿；注释描述的是修复前的代码。分类：STALE-BEHAVIOR（测试注释）。
- 无见证分支：`retain_pane_size`（subscribe 字段）与服务端保留开关在 api 包测试中都没有用例（检索不到该字段名），恢复被跳过这一分支没有见证；第一次读尺寸失败时不恢复（server/internal/api/pane_geometry.go:62–66）同样没有用例。
- 缺陷线索（静态，低可信度）：面板几何记账表按 ref 建条目、从不删除（server/internal/api/pane_geometry.go:44–47@f41ed2682），守护进程生命周期内每个订阅过的不同 ref 都留下一个小条目。影响很小，需运行时观察确认。
- 副作用说明：恢复走与订阅相同的尺寸原语，它会把窗口选项设为 `window-size latest`（server/internal/bridge/bridge.go:461@f41ed2682），该选项不会被还原为订阅前的值。这是桥接层的设计，不在本契约的见证范围内。

## 谱系 / Lineage

- fix-host-pane-geometry-accounting（leader 2026-08-13 裁定）：新增面板级记账与统一拆除路径；曾有一个天然假绿用例（单客户端两次同尺寸）被删除。现存四个用例与 TestUnsubscribeRestoresOriginalPaneSize 在两次账本运行中均为绿。
