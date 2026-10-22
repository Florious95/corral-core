# DP-01 · Cursor公开事件准入与安全Fallback披露边界

> **Sol正式裁定，版本1.0.0，可施工。** 批准修正生产组合根的命名空间错配，但**不批准只补几个名称就盲目允许整份原生JSON**。本裁定不改v1/1.1 wire或Card Schema；只固定内部归一化准入、数据分级和Fallback内容。基于主树`2e819173fb3d07ab6fe8246aa2ad40e011c77409`、M4开发树`49054923bdbf061c11f0b0e68e7f94ec5079091d`及公开施工源审查。

共同正本：[CTR-06](CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-1.1](CTR-1.1-CURSOR-INTERACTIONS.md)、[M4接线](../blueprints/CURSOR-GUI-M4-WIRING-SPEC.md)、[IJ-01](ADR-M4-INGRESS-JOURNAL.md)。披露与源数据保真有先后：**只有已获准公开的字节才能保真归档；未知/私密原文不能以Fallback之名出端。**

## 1. 客观根因与必须一并堵住的混淆

`cmd/agentmirrord/common_native.go:nativeCommonOptions`当前callback仅认`session/update`、`session/request_permission`、`cursor/ask_question`、`cursor/create_plan`。但`native_events.go/mapper.go/thinking.go/diff.go`实际按归一化名称查询，如`cursor.agent_message_chunk`、`cursor.tool`。普通合法文本会被该callback拒绝；全true fixture绕过了这根生产线，不能证明组合正常。[源策略字面谓词复现收据](../blueprints/evidence/cursor/m4-cursor-disclosure-ruling.json)确认6个必需归一化名称当前全被拒绝；这是源码支持的准入谓词复现，不冒充完整网络利用/修复验收。

两个命名空间必须分开：

- **原生传输方法**：`session/update`是经过认证且有session绑定的外层分派，不是可以整体公开归档的内容类型。
- **内部公开内容类型**：下表的literal由可信adapter分支产生，不是远端可任意声明的权限。特别禁止把未知原生`message.Method`或任意`"cursor."+sessionUpdate`直接传进generic Fallback，再借同名白名单放行。

否则，远端把method写成`cursor.agent_message_chunk`或`cursor.tool_content`就可能冒充已批准的内部类型。反向request方法名若以notification到达（例如无ID的session/request_permission），也不能凭同名白名单公开其params。**字符串精确白名单仍不等于来源证明**；必须先有封闭分派、方向/ID类别、scope/phase检查及类型化公开投影。

## 2. 归一化公开准入正本（精确匹配，集合闭合）

### 2.1 结构化公开类型P

| 唯一名称 | 合法来源/准入前置 | 可公开内容；不能附带的原生余项 |
|---|---|---|
| `cursor.agent_message_chunk` | 已绑定session/update、kind恰为agent_message_chunk、已验证公开text block | 实际正文；丢弃/隔离未知_meta、headers、私密annotations等，不归档整份RPC envelope |
| `cursor.user_message_chunk` | 同上、kind恰为user_message_chunk | 用户公开正文；不把控制/认证字段当用户消息 |
| `cursor.agent_thought_chunk` | 仅明确公开agent_thought_chunk、有当前turn绑定，隐私标记已核 | 公开思考文本；当前AppendThought传入的JSON string属于已分类文本，不从unknown reasoning补造 |
| `cursor.tool` | 同session的tool_call/tool_call_update，ToolID/原turn关联验证 | 已定义的公开工具信息、参数/输出/内容；控制ID/原始RPC元数据与公开资源分开；未知content不默认公开 |
| `cursor.verified_diff` | 既有完整来源/路径/计数核验及披露授权 | 已批准公开的完整patch；不能由普通片段或远端同名method取得此级别 |
| `cursor/update_todos` | 已支持的reverse request或notification，scope/merge/结构已核 | 公开待办content/status及必要展示ID；native控制标识/未知参数不借raw_resource外泄 |
| `session/request_permission` | 已知human request、有正确session/tool/turn绑定 | 公开且足够明确的scope/工具内容、主机公共审批ID/choices；native request ID/opaque option映射只留服务端 |
| `cursor/create_plan` | 同上，原生已支持plan流程 | 公开name/plan与明确审批范围；拒绝仍按原accepted/rejected/cancelled语义，不变成method-not-found伪接受 |
| `cursor/ask_question` | 同上且有资格响应端 | 公开title/questions/labels、主机映射的question/option ID；不公开私有native RPC ID/映射表，不新增自由文本答案 |

### 2.2 继承父级授权的公开降级类型D

| 唯一名称 | 必须保留的证明 |
|---|---|
| `cursor.tool_content` | 源于已批准公开tool记录中的允许内容，父tool/turn与字节/投影关联成立；未识别的block只走§3安全摘要 |
| `cursor.diff_fragment` | 已批准公开tool中的公开diff片段，只读Fallback，无伪造行号；来源不明或带未知私密字段不能原样归档 |
| `cursor.diff` | 源于已经批准披露的verified patch在渲染/计数/大小降级时使用；不能以此绕过上游路径/披露拒绝 |

D不是另一组宽松入口；不能接受远端同名方法或任意对象。确能证明全部字节为公开时，沿既有Mapper.Fallback保留这些字节；否则不提供lossless原文，转§3安全摘要。

### 2.3 唯一安全摘要类型S

`cursor.public_fallback`是**新增内部保留名称**，只允许主机受信分类器生成、符合[完整SafeFallback Schema](../schemas/m4/safe-fallback.schema.json)且compact编码≤1024字节的安全记录。不是原生method，不接受native直接注入，即使其JSON碰巧符合Schema也不构成来源授权。

生产公开准入集合只有P的9项、D的3项和S的1项，**共13项**。`session/update`不在此集合；它只在native envelope分派层合法。`cursor.session_update`、`cursor.rpc_error`、`cursor.stop_reason`、`cursor/task`、`cursor/generate_image`等**不是raw披露白名单**，仅可由下节明确规则转为S。

不得使用`cursor.*`、HasPrefix、任意成功JSON、名字正则或“原生看起来可信”做兜底allow。main callback参数应称kind而非method，并复用一份host-owned标准策略（建议`hostfacade.CursorPublicDisclosure`）；native scope/control解析仍属于adapter。fixture网络/E2E必须装同一生产策略，不能再用全true代替它。

## 3. 未知/错误的安全Fallback：只生成白名单摘要

### 3.1 共同数据流

先验证来源阶段、原生session/instance/turn绑定、frame/JSON预算与重复键；再分类为已知公开、未知公开布局或禁止私密来源。保留raw source不可变，另构造允许公开的投影字节；`Disclosure`仍是对所给字节的bool授权，不能在callback内暗改raw slice/声称未变。

控制必需的native ID/option映射可以在服务端私有控制账本保存，不能把这份控制记录或完整Params作为Card.RawResource。展示档案/Blob/IJ记录只接收公开投影或安全摘要。**metadata属于同一RPC不等于metadata可披露。** 正常Approval/Plan构造中当前直接archive(request.Params)的路径必须改为明确公开scope资源；Questionnaire使用公共Body的方向可沿用，但原生映射仍私有。若无法安全保留足以知情批准的scope，就取消/拒绝该原生请求并给安全只读说明，不生成看似可放心批准的残缺审批。

未知公开内容调用独立`SafeFallback`路径，不将原文传给generic lossless Fallback。生成现有FallbackRawCard：body.provider_type固定`cursor.public_fallback`，reason仍为既有unsupported/invalid/oversized/capability_unavailable；summary与preview明确“安全摘要，原始未知/私密字段未收录”。raw_resource可为null，或只指向**安全摘要JSON本身**的授权Blob，绝不指向原始RPC/参数/错误。

UI复制动作必须标“复制安全摘要”，不是“完整原始JSON”。旧端也能读既有Fallback卡；没有新增wire字段。已批准公开的lossless fallback保持原语义，不能偷偷把安全摘要叫原始数据。

### 3.2 三类核心来源的规则

| 来源 | 允许保留 | 必须省略/禁止 |
|---|---|---|
| **未知/不支持的session/update布局** | 已绑定公开session上下文生成source_kind=session_update_unknown/invalid；已观测payload字节数；固定omitted/redaction标记 | 完整update、未知content/text/annotations/_meta、任意字段值/字段名列表、原始sessionUpdate字符串均不复制；未知kind本身也可能承载秘密 |
| **`cursor.rpc_error`** | **仅与session/prompt Call正确关联的native error响应**：source_kind=prompt_rpc_error，合法signed32 numeric code（否则null）、实际payload字节数、固定省略标记 | 不从任意含error字段的JSON猜来源；原error.message/data、RPC id、stack、headers/auth/retryToken/account/login payload全部不转发。初始化/认证阶段错误不经此卡片出口，沿既有有限脱敏启动失败 |
| **`cursor.stop_reason`** | 既有已认枚举按原流程处理；未知时source_kind=prompt_stop_reason_unknown和省略标记 | 不复制整份result或未知stopReason字符串；“像identifier的字符串”也可能是token，不以正则视为安全 |

原已认stop reason是`end_turn/cancelled/max_tokens/max_turn_requests/refusal`；未来新增值须有native证据/独立增量，不为保真自动回显任意未知串。safe摘要不改变native outcome：RPC错误仍是错误、unknown仍unknown，不因有卡片就报成功/自动重试。未知stopReason原文也不能借`Event.Operation.StopReason`、后续metadata、result_resource或IJ旁路保留/外发；内部只记明确“未知/已省略”分类及真实call已返回事实，不把替代分类谎称为原生已认原因。

已支持但未实现的`cursor/task`、`cursor/generate_image`仅在当前受支持public-session请求上下文生成对应cursor_task_unsupported/cursor_generate_image_unsupported摘要，原params中的prompt/URL/metadata不随之公开；响应仍明确cancel/不支持，不下载/执行。未知tool block/diff/interaction布局分别用Schema列出的固定source_kind；没有private-source→public-source的自动转换。

### 3.3 摘要字段是完整封闭集合

SafeFallback JSON恰含：schema_version=1、source_kind（9个固定值之一）、redaction=metadata_only、payload_bytes（0..64MiB）、native_error_code（signed32或null，非prompt_rpc_error必须null）、omitted=true。完整定义和条件约束在独立Schema文件，不是宽泛anyOf或任意object。

没有自由message、原method、unknown kind、raw、data、headers、URI、原文hash、base64/hex dump或字段名列表；哈希与编码也不能把秘密变成可公开内容。Schema证明结构，不证明来源；分类器/phase/session provenance必须同时成立。超过frame预算或无合法scope/JSON时沿既有协议失败，不从一份无上下文的认证/private数据猜一张卡。

**保真的真实边界：** 该路径保留“发生了哪类不支持/错误、公开numeric code与省略事实”，不保留未知原文。无法同时保证任意原文完整可见与其中秘密绝不泄露；优先后者并明确展示信息缺失，不能对用户声称无损。主机日志也不额外转储被省略原文。

## 4. 明确禁止的来源与内容策略边界

初始化/认证/登录、token刷新、challenge/proof/credential、private RPC、仅assistant可见/显式私密内容、未经授权的其他session，均不能落公开fallback。无论message.Method伪装成哪个P/D/S名称，都先按native dispatch/source phase处理。显式DisclosureDenied保留安全失败；禁止catch该错误后把同一raw重新包成FallbackRawCard。

已知公开slot的正文/工具内容还须经过现行host内容策略；检查必须在丢弃其privacy/audience标志之前进行。未知annotations/_meta不归档；明确私密或非user可见标记不能变成Thinking/普通文本。保护本系统在当前进程掌握的认证材料可做额外精确匹配/拒绝，但不得读取凭据文件原文给测试/模型，也不能以一组regex声称能识别所有秘密。

本规范隔离protocol/auth/private元数据，并不作“自动发现任意自然语言或用户文件中的所有未知秘密”的通用DLP承诺。公共正文来自受支持公开协议slot和已授权资源，不来自猜测。若known slot无法确定披露，拒绝/可见说明，不降级成原文复制。

## 5. 状态与故障边界

| 分类结果 | 动作 | 状态/安全边界 |
|---|---|---|
| 可信known公开源，内容策略通过 | 规范化公开数据→按P/D literal检查→现有Card/文本 | 原生事实/顺序/CAS不变，公开Blob与IJ只持公开字节 |
| 可信公开上下文但布局未知 | 生成S摘要→同一真实投影/持久路径→只读Fallback | 不给执行/审批动作，不默认关闭正常turn，不冒充完整格式支持 |
| phase/scope无效或明确private/披露拒绝 | 原有有限安全失败/隔离；必要时unknown/RecoveryRequired，native请求取消/拒绝 | 不出原文Fallback、不自动批准/重投；不把损坏Frame当合法连续消息ack |
| S构造/Schema/持久/资源失败 | fail-closed并保留真实错误原因 | 不换成另一个raw兜底、不假成功 |
| native RPC本身错误/unknown stop | 仅呈现允许摘要，保留原native操作结果 | 安全过滤不等于调用成功，也不改变NF-01/IJ前缀屏障 |

## 6. 双轨验收与生产组合防盲区

Tester沿M4私有suite独立写下述红测；Developer只读这些公开义务、Schema例子和失败结果，不读私有实现。

| ID | 必测 |
|---|---|
| DP-T01 | 直接使用nativeCommonOptions装出的**同一生产Disclosure**，合法普通文本/user/公开Thinking/tool/diff/todos不被命名空间错配拒绝；不能全true fixture |
| DP-T02 | P9/D3/S1精确集合；原生method伪装`cursor.agent_message_chunk/cursor.tool_content/cursor.public_fallback`或把permission request变notification，均不得绕dispatch，即使params像合法公开DTO |
| DP-T03 | unknown session/update、未知kind中携带合成credential canary、恶意字段名/嵌套_meta/URL，安全Card/Blob/复制/IJ/日志中均没有canary或其可逆编码 |
| DP-T04 | prompt rpc_error.message/data/stack含canary，只公开合法code和安全摘要；认证/初始化error绝不进入此Card路径 |
| DP-T05 | unknown stopReason本身就是canary，结果/usage附带敏感字段；均不出端；已认枚举与native outcome保持原事实 |
| DP-T06 | permission/plan/question含native RPC/option映射与私有余项，服务端响应映射仍正确，公开scope/资源没有私有标识；审批scope不足时不允许盲批 |
| DP-T07 | known公开文本/工具的明确private/audience标记在丢弃元数据前被执行；DisclosureDenied不被raw fallback吞掉 |
| DP-T08 | SafeFallback所有字段/额外字段/错误code类型/非error code条件/1024字节上限均核；native伪造符合Schema的对象仍不获得来源授权 |
| DP-T09 | 已明确批准公开的lossless fallback仍保留公开全文；安全摘要明确原文未存，复制不谎称完整原始JSON |
| DP-T10 | 在真实main组合的无模型TLS/HTTP/WS链路与标准生产策略中复跑普通prompt、错误、未知layout与反向交互；IJ/NF/旧Pi/Grok/TUI回归及资源有界不退 |

canary是Tester生成的假秘密，绝不从真实token/密钥/用户profile取值。证据只记kind分类、bytes、scope/phase是否匹配、结果与脱敏关联；不打印原文证明“已经删掉”。公开Schema验证不证明生产分派/过滤正确；必须验证所有公开出口，而不是只检UI preview。

**本裁定交付的是可执行安全边界，不是修复已验收。** Developer要同时修复生产标准策略、封闭native→归一化映射与不安全raw fallback出口；仅把6个字符串加入列表不满足本裁定。可逆细节由其按现有模式实现，不更改冻结Schema、不加入广泛通配符。
