# 提问请求成为按已存问题校验答案的问卷 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 问卷不是审批：多题、单选/多选与必答都按原生请求保存；对外只给主机生成的问题与选项 id，原生 id 留在主机上。
2. 答案按主机保存的原始问题校验，而不是按客户端拿到的卡片：客户端改掉卡片上的"必答"标记也放宽不了校验。
3. 没有任何有资格回答的客户端时立即取消（原因 `unavailable_client`）；一个旧版读者看到降级卡片并不代表没有人能回答，因此不会触发取消。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:352 问卷 body "questions（稳定 id/prompt/options{id,label}/allow_multiple）" | 字段名是 `question_id` 与 `option_id`，并多了 `required`（server/internal/cursorprovider/surface.go:87-99@f41ed2682）；状态集合、16 题 / 32 选项上限与答案字段一致 | RENAMED |
| server/acceptance/cursor_gui/README.md:43-48 QuestionnaireCard 字段与"只有 answer 携带 answers，skip/cancel 不得携带" | surface.go:107-120、interactions.go:529-538@f41ed2682 | MET |

## 谱系 / Lineage

- d44cf96d7（2026-10-19）引入问卷交互。
