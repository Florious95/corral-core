# 无法识别的 Cursor 内容成为只读降级卡片，除非披露策略拒绝 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 降级卡片保存原始字节的完整归档，预览只是字面文本，不把原始对象提升为可执行的卡片。
2. 披露拒绝是安全失败，不是"可读的降级"：被主机策略拒绝的内容不会以降级卡片的形式出现，而是让投影报错并终止绑定。
3. 旧版读者看不懂思考卡片或问卷卡片时，按读者单独降级显示，卡片身份与版本不变；这只是显示，不回答、不取消，也不修改底层问卷。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:210（V36）"code/message/data 脱敏" | 原生错误对象被完整归档进降级卡片（server/internal/cursorprovider/adapter.go:602-604@f41ed2682），唯一的控制是主机的允许/拒绝披露判断（mapper.go:63-68@f41ed2682），它不能脱敏 | UNENFORCED |
| 同文件 :230 子任务/环境类工具"不记录环境变量/凭据" | 每个工具的 rawInput/rawOutput 原样归档（mapper.go:154-168@f41ed2682），只有披露判断能拦截 | UNENFORCED |
| 同文件 :350 旧 profile 的思考"合法落为 FallbackRawCard(provider_type=cursor.agent_thought_chunk)" | 按读者降级时 provider_type 取原卡片类型 `ThinkingCard`（mapper.go:420-423@f41ed2682） | RENAMED |
| server/docs/blueprints/CURSOR-GUI-M4-WIRING-SPEC.md:13 "未知布局/rpc_error/stop_reason 只走安全摘要，不用 cursor.* 或任意 method 字符串兜底" | 适配器发出 provider_type 为 `cursor.rpc_error`、`cursor.stop_reason`、`cursor.<kind>` 以及原始方法名的降级卡片（native_events.go:112、171、247，adapter.go:604、612@f41ed2682）；文中所说的 HostFacade 不存在 | UNENFORCED |
| server/internal/cursorprovider/README.md:14-15 "Options.Disclosure……must reject secrets and must not mutate source bytes" | 代码只要求它非空（adapter.go:110@f41ed2682）；f41ed2682 上唯一的实现是测试里全部放行的函数，没有任何代码拒绝密钥 | UNENFORCED |

蓝图比对由一个只读子代理完成，本构建者抽查了 :210、:350 与 M4:13 的锚点。

## 谱系 / Lineage

- d44cf96d7（2026-10-19）引入降级卡片与按读者降级。
