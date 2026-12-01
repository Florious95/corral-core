# Cursor 扩展方法与未知原生请求都会得到答复，绝不悬挂 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 原生阻塞式的反向请求必须有答复，否则代理会一直等：未知方法回复 -32601 并保留一张降级卡片；子任务与生成图片无法证实结果，统一回复取消，不捏造产物。
2. 待办列表只做保存：回复 `accepted` 只表示收到并存下，不表示待办已执行。
3. 未知阻塞方法会顺带请求取消当前回合，但回合是否结束仍只由原生的提示响应决定。

## 代码对照 / Contradictions

本契约没有任何单元见证：范围内没有用例发送 `cursor/update_todos`、`cursor/task`、`cursor/generate_image` 或未知的反向方法（有界检索）。

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:197（V23）与 :258 "task 的 completed 回应只确认已展示既有原生完成事实" | `cursor/task` 与 `cursor/generate_image` 总是生成降级卡片并回复 `cancelled`（server/internal/cursorprovider/native_events.go:324-328@f41ed2682），不存在 completed 路径 | WEAKER |
| 同文件 :213 "未知反向请求回复 -32601 并取消当前回合" | native_events.go:329-341@f41ed2682 | MET（未经运行验证） |

## 谱系 / Lineage

- d44cf96d7（2026-10-19）引入扩展方法处理。
