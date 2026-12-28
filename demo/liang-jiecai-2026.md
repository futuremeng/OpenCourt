# 梁杰财案三件套完整案例演示（liang-2026-brooklyn）

演示日期：2026-12-28 · 分支：`demo/liang-jiecai-case` · 复跑入口：`bash demo/run-demo.sh`

三件套指：**OpenLaw/OpenLawData**（法条侧，绝对路径只读）、**OpenCourt/OpenCourtData**
（推演引擎 + 数据仓，推演侧在本工作树）、**LocalCases/LocalCasesData**（语料侧，绝对路径只读）。
本案是推演首跑案：纽约布鲁克林地铁围殴致死案（受害人梁杰财，42 岁，中国籍厨师；
四名嫌疑人 12–17 岁；纽约州法、境外法域、起诉阶段无案号）。全程确定性、无需模型，
每个数字都贴了当次真实输出。

本文档四个部分：

| 节 | 内容 | 一句话结论 |
|---|---|---|
| ① | 全链路走一遍（语料→推演→归档） | 三仓门禁全绿，链路真实可复跑 |
| ② | 增量演示（12-16 后 12 条新事实 + 消解存储） | 台账级更新不动首跑台账，增量独立可复跑 |
| ③ | 法条对照（OpenLawData 检索纽约州法） | 预期为空，实锤「境外法域纵向缺口」 |
| ④ | 三件套作用评估表 | 贡献、量化数、缺口，逐仓如实记账 |

---

## ① 全链路：语料 17 条 → 推演引擎 → 数据仓归档

### 1.1 输入侧：LocalCasesData 第四套语料（只读）

`/Users/futuremeng/github/futuremeng/LocalCasesData/data/liang-jiecai-incident/`。
这是该仓第四套数据集，也是第一套**没有国内官方文书垫底**的：纽约少年案没有中文裁判
文书可引，全部事实来自 6 篇中文媒体多源报道（腾讯/红星、凤凰网×2、新浪、界面、网易），
2026-12-10 采集并交叉核对。

- 门禁（发布门 `check_dataset.py` 的 6 个内置隐私模式）：**17 条全清**；
- 按编辑判断扣留 4 条背景记录（受害人家庭情况、代理律师、罗翔评论、马斯克捐款），
  全集 21 条留在 `local_data/`——「随源公开 + 不带发布者没公开的个人信息」；
- 五态是语料的内容而不是缺陷：3 条冲突记录（lji-cf-01 致命一击归属、lji-cf-02 人数
  表述、lji-cf-03 仇恨犯罪）两说并录、`resolved: false`、claims 各留出处。

复跑实测输出：

```text
======== ① 语料侧 LocalCasesData（输入：媒体多源报道 6 篇） ========
发布记录（门禁全清）:       17 条
本地扣留全集:       21 条
五态分布（跨记录累计）: {'多源一致': 14, '多源冲突': 6, '单源确认': 4, '转述待核': 2}
带 claims 的冲突记录: lji-cf-01, lji-cf-02, lji-cf-03
```

**输入/输出/门禁**：输入 6 篇媒体报道 → 输出 17 条发布记录（15 个存储列 + 溯源字段
`fact_states`/`claims`）→ 门禁：发布门隐私 6 模式全清 + 每行留来源 URL（含记录号片段）。

### 1.2 推演侧：OpenCourt 台账驱动测试（本工作树）

推演入口（与 `tests/eval/report-liang-2026-12-10.md` 同一入口）：

```bash
go test -run TestLiangJiecai -count=1 -v .    # 首跑台账 14 条，5 个测试
go test -count=1 ./...                        # 全量回归
```

事实台账 `tests/fixtures/liang-2026/facts.json`：14 条事实、五态标注、要件归属、
来源 URL 与引用片段（网页来源按 G-4 形态挂 URL+抓取时间+快照哈希，快照哈希逐份校验，
文本被改即复跑失败）。走的全是生产代码路径：建案 `App.CreateCase`、卷宗接入
`SaveDocument`、入库 `CaseScope.CreateFact`/`App.CreateFact`、状态达成
`App.UpgradeFact`（后端确定性重算）、冲突登记 `App.RunAggregate`、推演
`App.RunSimRound`、输出门禁 `App.CheckOutput`、脱敏 `App.RedactText`。

复跑实测输出（2026-12-28，`demo/run-demo.sh` 第②段）：

```text
=== RUN   TestLiangJiecaiFiveStates
--- PASS: TestLiangJiecaiFiveStates (0.02s)
=== RUN   TestLiangJiecaiGates
--- PASS: TestLiangJiecaiGates (0.01s)
=== RUN   TestLiangJiecaiSimulation
--- PASS: TestLiangJiecaiSimulation (0.01s)
=== RUN   TestLiangJiecaiCaseSpecifics
--- PASS: TestLiangJiecaiCaseSpecifics (0.01s)
=== RUN   TestLiangJiecaiConflictResolution
--- PASS: TestLiangJiecaiConflictResolution (0.01s)
ok      github.com/futuremeng/OpenCourt
```

五个测试各管一段：

| 测试 | 覆盖 | 关键断言 |
|---|---|---|
| FiveStates | 五态入库 | 5 条已溯源确认 / 5 条单源未补强 / 2 条存在冲突 / 1 条无依据（仇恨犯罪「搜证未结≠不存在」）/ 1 条对方主张（辩方） |
| Gates | 门禁三关 | 不引导、不消解冲突、不补全缺失；G-1 修复后冲突事实单说引用按 `CONFLICT_UNMARKED` 拦截，「两说并存」并列标注放行 |
| Simulation | 推演全流程 | STATEMENT→EVIDENCE→DEBATE→FINAL，9 轮含 4 轮被拦全程留痕；对方模拟为桩模型，门禁/守卫/漂移检测是真代码 |
| CaseSpecifics | 本案特殊性 | 境外法条检索 fail-closed 按法域分型、无案号如实留空、4 个英文/中文姓名一致脱敏、境外地址泛化到市级 |
| ConflictResolution | G-3 消解存储 | 人工消解落库、回填 `conflicts` 留痕、复升「已溯源确认」放行 |

全量回归复跑实测：

```text
======== ② 推演引擎：全量回归 go test -count=1 ./... ========
回归包数: 24（含 4 个无测试文件包），其中通过 20
失败包: 无
```

门禁对抗集（`eval/samples/gate_adversarial.jsonl`）：**28 条（必拦 12 / 必放 16），
0 漏拦 0 误拦**——其中 7 条是本案样本（PR#1 补 4 条、PR#2 补 3 条 CONFLICT_UNMARKED）。
（任务口径记 27 条，实测 28 条，以 `run-demo.sh` 实测为准。）

**输入/输出/门禁**：输入 14 条台账事实（7 来源 6 份卷宗）→ 输出五态台账 + 9 轮推演
记录 + 脱敏审计 → 门禁：7 类违规规则（NO_GUIDANCE / HALLUCINATION / REF_UNVERIFIED /
OPPONENT_CLAIM_IN_FACT / CONFLICT_UNMARKED / CITATION_INVALID / LAW_REPEALED）+ 三关
逐条验 + 对抗集全对。

### 1.3 归档侧：OpenCourtData 对照（只读）

`/Users/futuremeng/github/futuremeng/OpenCourtData/cases/liang-2026-brooklyn/`——
两仓纪律：**数据仓只推 gitea 私有远端**（`jiulultd/OpenCourtData`），代码仓只推
GitHub；出入以数据仓为准回改。

```text
归档事实台账:       15 行（首行五态汇总 + 14 条事实）
{"case": "梁杰财纽约布鲁克林地铁围殴致死案", "jurisdiction": "美国纽约州（境外法域）",
 "collected": "2026-12-10（多源交叉核对）",
 "five_state_summary": {"TRACED_CONFIRMED": 5, "SINGLE_SOURCE": 5, "CONFLICTED": 2,
                        "UNSUPPORTED": 1, "OPPONENT_CLAIM": 1}}
目录内容: facts.jsonl  sim-record.md  sources.md
```

对照结论：数据仓归档的五态汇总（5/5/2/1/1）与引擎 `FiveStates` 测试断言逐条一致；
`sources.md` 的 7 来源 URL 留档与台账 `sources` 段一致；`sim-record.md` 与代码仓
`tests/eval/report-liang-2026-12-10.md` 同文归档。

**输入/输出/门禁**：输入代码仓台账与推演记录 → 输出 JSONL 台账 + 来源留档 + 归档记录
→ 门禁：两仓纪律（数据仓只进 gitea 私有远端）、首行汇总机器可核对。

---

## ② 增量演示：12-16 之后 12 条新事实 + 冲突消解存储

### 2.1 增量台账（demo/facts-2026-12-28.json）

首跑台账 14 条**冻结在 12-10 不动**（那是当时口径的如实快照）；12-16 至 12-28 的进展
做成台账级增量 `demo/facts-2026-12-28.json`——格式与首跑台账完全一致（同一份 schema、
同一快照哈希纪律、同一五态词表），两台账并存、互不改写。事实底稿：
`bot-3/memory/liang-jiecai-facts.md` 轮四（12-16）至轮五（12-28）。

**12 条增量事实**（每条带来源 URL 与采集日 2026-12-28、五态标注）：

| ID | 事实 | 五态 | 来源 |
|---|---|---|---|
| FACT-LC2-01 | 17 岁 Gaddist 续在成人法院受审，不认罪答辩，下次出庭 **2027-02-08** | 已溯源确认 | CNN 12-16 + Gothamist 12-14 |
| FACT-LC2-02 | 15 岁女嫌 12-16 交康州 **Stamford** 母亲监管，虚拟监管+禁回布鲁克林（Ramseur-Usher 法官） | 已溯源确认 | LA Mag 12-17 + CNN 12-16 |
| FACT-LC2-03 | 13 岁 Rodriguez 家庭法院谋杀罪正式受审，辩方「致命一击」主张被地检驳回 | **单源未补强**（NY Post 口径，一手链接未留档） | CNN 12-16 |
| FACT-LC2-04 | 12-18 万寿 funeral home 告别式：市长马姆达尼致辞、州长霍楚尔、康州 AG William Tong 出席；同日下葬**斯塔滕岛** | 已溯源确认 | 每经 12-19 + 世界日报/联合早报 12-25 等 |
| FACT-LC2-05 | 辟谣：「Trump 出席葬礼」系假帖（伪造判定 12-18）；实迹仅**批签证**一层 | 已溯源确认 | International Skeptics 12-18 + Quartz 12-18 |
| FACT-LC2-06 | 12-24 声明：筹设 **We Are Jacky Liang Foundation**，Charles Russell Speechlys 两律师协办 | 已溯源确认 | 世界日报 12-25 + HK01 12-26 |
| FACT-LC2-07 | 律师团扩编：**莫虎 + 莫丽（Elizabeth Mo）主导**（莫丽＝莫虎之姐） | 已溯源确认 | 12-24 声明（多媒转述）+ 轮四社媒对号 |
| FACT-LC2-08 | 评估民事责任追责（对象未公布，留空）+ 联邦层面途径 | 已溯源确认 | 世界日报 12-25 + 联合早报 12-25 |
| FACT-LC2-09 | 募款：**12-19 快照 12,884,198 美元/165,252 笔**（第三方站 act4us）；**12-24 声明口径约 1296 万/约 16.6 万笔**；12-16 的 1268 万作废 | 已溯源确认 | 联合早报 12-25 + 每经 12-19 |
| FACT-LC2-10 | 12-27 恩平告知：**75 岁梁母当天获悉**（保密半月、备好医生救护车），牌位安奉祖牌旁 | 已溯源确认 | 红星/网易 12-27 + 新民周刊 12-27 |
| FACT-LC2-11 | 17 岁 Gaddist 名下 6 起暴力/财产记录（逐条列明、封存） | **存在冲突** | 中文先驱 12-10 |
| FACT-LC2-12 | 12 岁 Rodriguez 仅 2 次暴力前科 | **存在冲突** | CBS 12-10 |

五态分布：9 已溯源确认 / 1 单源未补强 / 2 存在冲突。数字纪律示例：募款口径演进链
950 万（12-08 目标）→ 1210 万（12-10）→ 1268 万（12-16，作废）→ 1288.4 万（12-19
快照）→ 1296 万（12-24 声明）——历史快照不作废、演进链逐段留痕。

**复跑**（`demo/run-demo.sh` 第②段增量部分，实测输出）：

```text
=== RUN   TestLiangIncrementalFiveStates
--- PASS: TestLiangIncrementalFiveStates (0.02s)
=== RUN   TestLiangIncrementalConflictResolution
--- PASS: TestLiangIncrementalConflictResolution (0.01s)
PASS
```

实现：`liang_jiecai_incremental_test.go`——9 份新卷宗按 G-4 形态接入（真 URL+抓取
时间+快照哈希，复跑纪律与首跑台账同口径），9 条经 `UpgradeFact` 后端确定性重算升
「已溯源确认」，1 条单源不硬升，2 条标「存在冲突」。

### 2.2 冲突消解存储的用法（前科归属冲突，12-11 已消解）

**背景**：12-10 的 X 汇总帖把「6 起以上暴力记录」记在 12 岁 Rodriguez 名下；同日两路
媒体口径为 6 起归 17 岁 Gaddist（逐条列明）、12 岁仅 2 次。两说并存，登记为
「存在冲突」，消解只有人工一条路。

**台账化记录**：增量台账 `conflict_resolutions` 段落存了 12-11 的消解结论（谁消解的、
依据哪两篇报道、结论是什么）；**引擎侧复演**在 `TestLiangIncrementalConflictResolution`
里跑通 G-3 修复后的完整存储链路：

```text
两说事实（FACT-LC2-11/12，CONFLICTED）
  → RunAggregate 汇聚器按要件「前科归属」分组 → 登记 1 组冲突（并列，不自动消解）
  → 消解前复升「已溯源确认」被拒（后端确定性重算拦截）
  → App.ResolveConflict（人工消解，绑定层保证 resolverIsHuman=true）
  → 落库 ListConflicts 读回已消解（重启不丢）
  → 回填 facts.conflict_id 留痕（冲突双方均回填）
  → 复升「已溯源确认」放行（消解结论进强态路径闭合）
```

这套存储出口是 P0 缺口 G-3 的修复产物（PR#2）：修复前人工消解只改内存、重启即丢。
同一断链在首跑台账的「致命一击归属」冲突上由 `TestLiangJiecaiConflictResolution`
验过（那组冲突**至今未消解**，如实并列——两案素材互为对照：一组消解了、一组没消解）。

---

## ③ 法条对照：OpenLawData 检索纽约州法（预期为空，如实记录）

OpenLawData 现有语料是**中文药监域**（NMPA 等）+ 联邦/域外法条层。在本案上检索
「纽约州法 / 未成年刑法 / gang assault」——命令与实测输出如下（`demo/run-demo.sh` 第④段）：

```text
法条总数: 251211
Q1 按名称含「纽约」: 0
Q2 按名称含「未成年」: 99（全部为中文法域法，如未成年人保护法）
Q3 美国法域构成（州法 vs 联邦）:
  联邦规章 × 8258                    ← 美国法域 8258 部，全部是联邦 eCFR，零州法
Q4 全文检索 Penal Law（命中归属核验，前 5 部）:
  11 篇 · PART 21—VETERAN READINESS AND EMPLOYMENT AND EDUCATION
  7 篇 · PART 404—FEDERAL OLD-AGE, SURVIVORS AND DISABILITY INSURANCE
  4 篇 · PART 19—DISTILLED SPIRITS PLANTS
  3 篇 · PART 3—ADJUDICATION
  3 篇 · PART 28—EXPORTATION OF ALCOHOL
Q5 引擎侧 fail-closed（境外法域分型报错，见 TestLiangJiecaiCaseSpecifics）
```

Q4 的 97 条全文命中全部是联邦 eCFR 条文里的字符串巧合（Veteran Readiness 等），
**没有一条是纽约州 Penal Law**——检索行为诚实，不冒充「语料里没有纽约法」为「纽约
不存在」，也不静默返回空列表。

**定性：境外法域纵向缺口**。三件套里语料层（LocalCasesData 已跑通纯媒体来源）和
推演层（OpenCourt 全绿）都接住了境外案件，唯独法条层从零开始：境内有 NMPA 药监域
纵深，境外连「纽约州有没有未成年刑法」这一层都无法回答。引擎侧的补救（G-5，PR#3）
只做到了**报错诚实**：`SearchLaw` 按法域分型报「境外法域/法条源未配置」并指向类案
检索出路——行为对，但用户永远得不到纽约州法条文。

**最小可行补法建议（不实施，只给一条）**：NY Penal Law 关键条文最小集入库——
`15.00`（加重攻击 Aggravated Assault）、`15.05`（gang assault 定义）、`125.25/125.27`
（二级/一级谋杀，对应本案 seek 升级与 17 岁嫌四项指控）、Family Court Act § 1.05
（少年法院管辖）等少年司法相关条款，约 10–20 部/条，走 OpenLaw 现有 ingest
通道（`confirm_status=pending` 人工确认，留证只追加），法域标注字段沿用 `jurisdiction`
既有词表加「US-NY」。够本案引用即可，不追求纽约州法全量。

---

## ④ 三件套作用评估表

| 仓 | 在本案中的角色 | 贡献与量化数（2026-12-28 实测） | 暴露的缺口 |
|---|---|---|---|
| **LocalCasesData** | 语料承载：第四套数据集，纯媒体来源可发布规则的**试点** | 发布 17 条 / 扣留 4 条（全集 21）；发布门 6 隐私模式全清；3 条冲突记录两说并录带 claims 出处；每行留来源 URL+记录号片段；五态词表自建（多源一致/单源确认/多源冲突/转述待核/缺失） | 语料冻结在 12-10 采集日，12-16 后的增量（本演示②的 12 条）尚未回流该仓；无国内官方文书垫底是该套语料的先天约束 |
| **OpenCourt**（代码仓） | 推演引擎：台账驱动、确定性、无需模型 | 首跑台账 14 条 + 增量台账 12 条；5+2 个台账测试全绿；全量回归 24 包（20 个有测试包）0 失败；对抗集 28 条 0 漏拦 0 误拦（含本案 7 条）；门禁 7 类违规规则 + 三关；本案直接催生 10 个缺口（P0×3/P1×4/P2×3），**P0/P1 共 7 个已修复合入**：PR#2 `ff4acb7`（G-1 冲突并列标注 / G-2 案号字段 / G-3 消解存储）、PR#3 `e76ed09`（G-4 网页溯源形态 / G-5 境外法条报错分型 / G-6 境外地址脱敏 / G-7 姓名词边界） | P2×3 未修（G-8 境外案由要件库入口 / G-9 媒体转述分级 / G-10 英文日期时间线）；推演对手侧是桩模型，真实对抗要等模型接入 |
| **OpenCourtData**（数据仓） | 推演归档：出入以本仓为准回改 | 归档 15 行（首行五态汇总机器可核对 + 14 条事实）+ sources.md 7 来源留档 + sim-record.md 推演记录；两仓纪律落地（只推 gitea 私有远端） | 两仓纪律的成本：每次事实更新要**双仓两处改**（代码仓夹具 + 数据仓归档），本案增量 12 条尚未回改数据仓；归档靠人工对照，无机器同步 |
| **OpenLawData** | 法条支撑：本案最弱一环 | 法条 251,211 部 / 条文 292 万级；美国法域 8,258 部**全部为联邦 eCFR**；纽约州法 0 条（Q1–Q4 实测）；引擎侧 fail-closed 诚实报错（G-5 已修） | **境外法域纵向缺口**（③ 定性）：州法层零覆盖，纽约州 Penal Law 一条都没有；最小集补法建议已给（③ 末段），未实施 |

**总评**：本案把三件套的接缝全部跑出来了——语料层证明了「无官方文书也能发布」，
推演层用真实案件把 7 个 P0/P1 缺口修回合入，法条层暴露了从零开始的纵向缺口。
最贵的一课是法条侧：前两层的纪律（来源留档、五态、门禁）境外案件全都接得住，
唯独「纽约州法」这四个字在三件套里无处落库。

---

## 附：复跑清单

```bash
bash demo/run-demo.sh        # 全链路一键复跑（①②③④ 全部实测输出）
# 或分步：
go test -run TestLiangJiecai -count=1 -v .            # 首跑台账 14 条
go test -run TestLiangIncremental -count=1 -v .       # 增量台账 12 条 + 消解存储
go test -count=1 ./...                                # 全量回归
```

产物清单：`demo/liang-jiecai-2026.md`（本文）、`demo/facts-2026-12-28.json`（增量
台账 12 条 + 消解存储记录）、`demo/run-demo.sh`（可复跑脚本）、
`liang_jiecai_incremental_test.go`（增量测试实现）。只读依赖：
`~/github/futuremeng/{LocalCasesData,OpenCourtData,OpenLawData}`（可用 `GITHUB_ROOT`
覆盖）。
---

## 附2：数据仓归档回改（2026-12-28 收口，SHA 留档）

演示收口时 12 条增量已正式回改两数据仓（只推各自唯一远端）：

| 仓 | 提交 SHA | 远端 | 内容 |
|---|---|---|---|
| OpenCourtData | `2c3c727` | gitea 私有（jiulultd/OpenCourtData） | `cases/liang-2026-brooklyn/facts.jsonl` 追加 1 行增量汇总 + 12 行增量事实（追加不重写，增量行带 `collected: 2026-12-28`）；`sources.md` 增补 13 篇来源与 12-11 前科归属消解留档；`sim-record.md` 增补 2026-12-28 节（增量台账同源指针、`TestLiangIncremental` 入口、消解存储复演） |
| LocalCasesData | `7b92b4e` | gitea 私有（jiulultd/LocalCasesData） | data 17→27 条、local_data 21→32 条（manifest v1.1.0）；`check_dataset.py` 两 scope 实测 all checks passed（发布门 27 行全清、csv↔jsonl 逐行一致） |

**分账判据**（既有窄规则：随源公开 + 不带发布者没公开的个人信息）：12 条事实
→ 11 条语料记录（FACT-LC2-11/12 前科归属两说按冲突记录 lji-cf-04 合并、
两说保留于 claims、消解结论留痕）→ 10 条发布（庭审进展、葬礼、辟谣、家属声明、
募款数额——均在源上公开且落在案件事实之内）+ 1 条扣留（lji-tl-16 恩平告知线：
75 岁梁母与老家安排＝家属近况、案件事实之外，判据同 lji-fam-01）。
交叉印证来源 7 个（X 索引、NY Post、Quartz、新民周刊、HK01、茉莉花、CBS）
不承载独立记录，入 manifest `extra_references`。

OpenCourt 侧：演示分支 `demo/liang-jiecai-case` 已合入 main（合并 SHA
`450327d`，GitHub 远端；OpenCourt 惯例只推 GitHub——两仓纪律里数据仓才走
gitea 私有远端）。本条归档记录随收尾提交进 main。
