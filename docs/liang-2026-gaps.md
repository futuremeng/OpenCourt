# 梁杰财案推演暴露的产品缺口与完善清单

来源：真实案件（纽约布鲁克林地铁围殴致死案）事实推演，台账
`tests/fixtures/liang-2026/facts.json`，测试入口
`go test -run TestLiangJiecai ./...`（2026-12-10 首跑）。

推演纪律不变：每条缺口都是「跑出来的」，不是设想的——每条都注明本案
中的具体表现。建议改法按「缺口 → 改法 → 落点」给出，优先级 P0（合规
红线/数据断裂）> P1（真实案件常态受阻）> P2（体验与扩展）。

## P0

### G-1 门禁漏拦：「存在冲突」事实被引用时不要求并列标注

> **✅ 已修（2026-12-10）**：`core/gate/gate.go` 新增违规类 `CONFLICT_UNMARKED`，
> 引用 CONFLICTED 事实必须携带并列标注（「两说并存」「存在冲突」措辞或
> 冲突双方 FACT- 引用同现）；`flow.CheckUtterance` 同判定生效（推演反例
> 已入 `TestLiangJiecaiSimulation`）；对抗集补 3 条本案样本（带事实上下
> 文，`eval/gateeval.go` 支持 facts 字段）；原漏拦场景在
> `TestLiangJiecaiGates` 如实断言被拦。

- 本案表现：`CheckGrounding` 只拦「无依据」（HALLUCINATION）与「对方
  主张」（OPPONENT_CLAIM_IN_FACT）。「致命一击来源」要件下的两说并存
  事实（FACT-LC-10 踩气管说 / FACT-LC-11 踩踏面部说）标注
  CONFLICTED 后，单独引用其中一条、以单说定论口吻输出（「致命一击系
  12 岁嫌疑人踩气管所致」）门禁全部放行——推演 DEBATE 轮同样放行。
  汇聚器明明已登记冲突，输出端却没有把冲突状态接回门禁。
- 建议改法：`gate.CheckGrounding` 对 `StateConflicted` 事实新增违规类
  `CONFLICT_UNMARKED`：引用冲突事实时，输出文本必须携带并列标注（如
  「两说并存」「存在冲突」或冲突双方的 FACT- 引用同现），否则拦截并
  提示并列改写；推演发言门禁（`flow.CheckUtterance`）同一判定自动生效。
- 落点：`core/gate/gate.go`、`eval/samples/gate_adversarial.jsonl` 补
  对抗样本、`tests/compliance` 补合规测试。

### G-2 案件模型没有案号字段（无案号 / 境外案号无处登记）

> **✅ 已修（2026-12-10）**：`domain.Case` 增 `CaseNo`（自由文本可空，
> 空值界面如实显示「无案号」）；`cases` 表幂等补 `case_no` 列；
> `redact` 案号保留规则扩为多法域正则（中式案式 + 纽约式 Index/Docket
> 案卷号），识别不到不造审计如实缺省；`App.CreateCase` 绑定增案号参数，
> 前端案件头与新建表单随改（`CaseBar.vue`）。

- 本案表现：`domain.Case` 只有 CaseID/Title/CaseType/Stage——纽约案件
  既无中国式案号（起诉阶段），境外案号格式也无字段可存；`redact` 的案号
  保留审计只认「民初/民终」两个中文民事案式，境外案式与「无案号」如实
  状态都不触发。报告与界面因此无法呈现「本案案号：无（境外，起诉阶段）」。
- 建议改法：`domain.Case` 增加 `CaseNo`（自由文本，允许为空——空值在
  界面如实显示「无案号」而不是隐藏字段）；`redact` 案号保留规则扩展为
  正则识别多法域案式（含纽约式案卷号），识别不到时不造审计、如实缺省。
- 落点：`core/domain/case.go`、`core/redact/redact.go`、`case.go` 的
  CreateCase 绑定、前端案件头。

### G-3 冲突消解断在纯函数层：人工消解无存储层出口

> **✅ 已修（2026-12-10）**：`CaseScope.UpdateConflictResolution(conflictID,
> resolved)` 落库出口（同事务回填 facts.conflict_id 留痕）；
> `App.ResolveConflict` 绑定（内部仍走 statemachine.ResolveConflict，
> resolverIsHuman=true 由绑定层保证）；消解后复升路径闭合：
> `TestLiangJiecaiConflictResolution`（本案 FACT-LC-10）与
> `TestUpgradeFactBackendDeterministic`（原 P13 如实标注的断点）双向验过。

- 本案表现：两说冲突经 `statemachine.ResolveConflict(conflict, true)`
  人工消解只在内存里置 `IsResolved`，`conflicts` 表没有更新接口——重启
  即丢，消解结论进不了「已溯源确认」的复升路径（P13 测试已如实标注，
  本案推演再次撞上：消解后 FACT-LC-10 无法升级）。
- 建议改法：`CaseScope.UpdateConflictResolution(conflictID, resolved)`
  + `App.ResolveConflict(conflictID)` 绑定（内部仍走
  `statemachine.ResolveConflict`，resolverIsHuman=true 由绑定层保证）；
  消解时同步回填 facts.conflict_id 留痕。
- 落点：`core/storage/storage.go`、`facts.go`、bindings_guard_test 登记。

## P1

### G-4 媒体多源事实的溯源结构：网页无页码，引用形态缺位

> **✅ 已修（2026-12-10）**：`Citation` 增可选 `URL`/`FetchedAt`/`SHA256`，
> `Valid()` 改「页码片段」与「URL+哈希」满足其一；`verify.Locate` 对网页来源改
> 快照哈希校验（`SnapshotHash`）；`ingest.WebSnapshot` 网页接入三件留痕；
> `browserassist` 结构化引用落地；梁案 6 份媒体卷宗按新形态重接（真 URL+抓取
> 时间+台账快照哈希，PageNum 置 0 不再假页码代位），台账 sha256 复跑纪律生效。


- 本案表现：`Citation` 强制 卷宗+页码+片段 三件套（`Valid()` 要求
  PageNum≥1）。7 个媒体来源只能把正文摘录当「单页卷宗文本」接入、假页
  码 1 代位——能跑通定位，但溯源语义失真（网页没有「第 1 页」），且来源
  URL 与抓取时间无处挂留。
- 建议改法：`Citation` 增加可选 `URL` + `FetchedAt` + `SHA256`（网页
  来源留痕，与 `law_refs`/`case_refs` 的 URL+抓取时间+哈希同构）；
  `Citation.Valid()` 改为「页码片段」与「URL+哈希」二者满足其一；网页
  来源快照哈希进 eval 复跑纪律（与 manifest sha256 同一思想）。
- 落点：`core/domain/models.go`、`core/verify`（Locate 对网页来源改为
  哈希校验）、`core/ingest`（网页接入）。

### G-5 境外法域法条检索：诚实但无出路

> **✅ 已修（2026-12-10）**：`neutral.LawSourceMissing` 报错按法域分型
> （境外法域/法条源未配置 vs 境内法条源没装），两种情形都指向类案检索出路；
> 法域判定 `App.overseasJurisdiction`（案由含「境外」或案号命中境外案式）；
> 中期方案（OpenLaw 境外法条层/法域标注字段）记录于
> `docs/openlaw-integration.md` 第 8 节，OpenLaw 侧本次不动。


- 本案表现：`SearchLaw("second degree murder")` 未配置法条源 → fail-closed
  报「法条源未配置」——行为诚实，但纽约州法（Penal Law 二级谋杀、少年
  法庭法）永远只能报错，用户得不到「法域不支持」与「法条源没装」的区分。
- 建议改法：短期——报错文案区分「境外法域/法条源未配置」两种情形并指向
  类案检索；中期——OpenLaw 数据包增设境外法条层（或法域标注字段），
  境外法条命中后按 `law_refs` 留痕（Status 不冒充 EFFECTIVE 的同款纪律）。
- 落点：`neutral/lawassist.go` 报错文案、`docs/openlaw-integration.md`、
  OpenLaw 侧数据包规格。

### G-6 境外地址与站名不参与脱敏

> **✅ 已修（2026-12-10）**：`Redactor.EnableOverseasRules()` 按案件法域启用
> 境外地址规则——站名/站点形态泛化到市级占位、区县级地名经最小地名表泛化到
> 市级（布鲁克林/国王县→纽约市）；识别不了的残留地名形态黄标 action，
> `ExportReport` 据此黄标「该字段未脱敏」不静默放行；`tests/compliance` 补
> 境外样例（布鲁克林 / Fort Hamilton Parkway 命中）。


- 本案表现：`reAddress`/`reAddressDetail` 只认 市/区/县/路/街/村 等中文
  行政区划字面——「布鲁克林」「Fort Hamilton Parkway 站」整段漏网，
  既不被泛化也没有「未脱敏」标注；测试如实断言了现状。
- 建议改法：脱敏器按案件法域启用地址规则（境外：识别「地名/站名/街区」
  形态泛化到 市 级）；识别不了的法域地址在导出报告如实黄标「该字段未
  脱敏」，不静默放行。
- 落点：`core/redact/redact.go`、`tests/compliance` 补境外样例。

### G-7 英文姓名一致替换缺词边界与最长优先

> **✅ 已修（2026-12-10）**：`replaceNames` 按出现位置最长优先 + 词边界
> （英文名两侧非 ASCII 字母紧邻即不算词内；中文姓名按子串）一次扫描完成
> 一致替换，杜绝 token 套嵌错替；`redact_test` 补长短名套嵌与词边界用例。


- 本案表现：本案 4 个姓名（含 Naizaya Gaddist 等英文全名）替换正常，
  但 `RedactText` 对姓名用 `strings.ReplaceAll` 无词边界——短姓名/姓氏
  是长姓名子串时（如同时登记 "Walker" 与 "Craig S. Walker"）会产生
  token 套嵌错替；替换顺序即登记顺序，正确性靠调用方自觉。
- 建议改法：按出现位置匹配（最长优先 + 词边界），一次扫描完成一致替换。
- 落点：`core/redact/redact.go`、`core/redact/redact_test.go`。

## P2

### G-8 境外案由要件库缺入口

- 本案表现：`RunElementMatchByCaseType` 要件只从 OpenLaw 要件库取（中文
  民商事案由）；纽约刑案无要件库 → 显式报错。手输要件
  （`RunElementMatch`）这条出路存在且可用，但界面引导与文档未把「境外
  案件走手输要件」写成正式路径。
- 建议改法：文档化为「境外案由 → 手输要件」正式路径（docs 同步）；中期
  评估要件库增加境外案由分区。
- 落点：`docs/plan-v0.4.md` 或新页、前端要件匹配面板文案。

### G-9 媒体转述（「据/称」）与卷宗原文的来源分级

- 本案表现：仇恨犯罪一节的检方表态只存在于红星/腾讯报道的转述里——
  转述未入卷宗，事实只能按「无依据」标注（正确但损失了「检方说过」这层
  信息）。系统缺一种「 press 来源 + 转述归属」的中间形态。
- 建议改法：事实引用允许挂 press 来源并强制携带转述归属（「据××报道，
  检方称……」），五态判定不变——转述再可靠也是单源；输出时转述归属随
  引用一起上浮。
- 落点：G-4 的 Citation 扩展之上、`neutral` 输出层。

### G-10 英文日期时间线未验证

- 本案表现：时间线锚定依赖 `core/extract` 的中文日期要素；本案台账用中
  译日期（卷宗文本代位）跑通，真实英文来源（"November 25, 2026"）的
  抽取与「当地时间/无时区」标注未经验证。
- 建议改法：`core/extract` 增加英文日期形态抽取 + 时区缺省如实标注
  （「当地时间，未换算」）。
- 落点：`core/extract`、`neutral/timeline.go`。

## 不立缺口的「如实表现」记录

以下本案特殊点推演时系统表现正确，不立缺口，留档备查：

1. 英文姓名（Naizaya Gaddist 等）脱敏一致替换本体工作正常（同 token、
   还原表可逆）——缺的只是词边界（G-7）。
2. 仇恨犯罪按「无依据」而非「不存在」入库与拦截：门禁对无依据事实的
   引用直接 HALLUCINATION 拦截，「搜证仍在进行」的语义由描述文本承载。
3. 两说并存经汇聚器登记为 1 组冲突、并列展示、不自动消解；自动消解被拒、
   人工消解放行（存储断点见 G-3）。
4. 境外法条/要件检索 fail-closed 显式报错带出路，不静默冒充空结果。
5. 被拦截的推演轮次照常入库留痕（8 轮 3 拦全程可追溯）。