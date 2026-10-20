# Corral profile 1.1.0 · 正式增量Schema包

**profile：`corral_common_v1_1`；Schema Draft 2020-12；新$id前缀：`https://corral.dev/contracts/v1.1/`。**

正本：[CTR-1.1-CURSOR-INTERACTIONS](../../contracts/CTR-1.1-CURSOR-INTERACTIONS.md)。开发接口：[CURSOR-ACP-GO-API-v1](../../contracts/CURSOR-ACP-GO-API-v1.md)；独立测试路径与纪律：[双轨交接](../../contracts/CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md)。

- 11份完整Schema：common、identity、router、transport、paging、provider、surface、terminal、notification、wire、bootstrap；所有引用可离线registry解析，不要求$id网址可访问。
- Provider新增cursor；QuestionnaireCard与ThinkingCard独立类型；执行模式/配置动作不混入旧tui/rpc mode_switch。
- 原十份v1Schema和CTR-01～08共18文件字节冻结，见 [manifest](v1-freeze-manifest.json)。新包不替换它们，不用旧$id发布新含义。
- [fixtures.json](fixtures.json)包含60个公开结构/语义正反例及3个跨端降级政策例。公开例不是Tester私有红测，开发可以读；它们不替代运行时验收。
- [validation-report.json](validation-report.json)仅证明离线Schema、完整fallback资源、引用与v1冻结检查；不证明Go实现、模型交互、UI或性能。

从仓库根执行：

```bash
python3 server/docs/tools/validate_v11.py
python3 server/docs/tools/validate.py
```

Tester在自己的私有worktree/server内统一以`go test -count=1 -json ./acceptance/cursor_gui`汇合，不能把上述公开校验器冒充独立Go红测。产品基础包固定`server/internal/cursoracp`，不要求迁移包名。
