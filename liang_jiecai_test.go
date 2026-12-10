// 梁杰财案（纽约布鲁克林地铁围殴致死案）真实案件事实推演（v0.4 后置：
// 用真实案件驱动产品完善）。台账：tests/fixtures/liang-2026/facts.json，
// 事实档案多源核对自 7 个媒体来源（URL 留档于台账 sources 段）。
//
// 本测试把「一条媒体事实如何入库、推演如何跑」全程走真实代码路径：
//   - 事实入库：有引用的走 App.CreateFact（回原文定位仲裁），带要件的
//     走阅卷同款 scope().CreateFact（与 RunReader 入库同一函数）；
//   - 五态达成：已溯源确认经 UpgradeFact 后端确定性重算；存在冲突经
//     汇聚器（RunAggregate）并列登记、不自动消解；仇恨犯罪＝无依据
//     （搜证未结，不是「不存在」）；辩方主张＝对方主张未验证；
//   - 门禁：不引导 / 不消解冲突 / 不补全缺失三关逐条验；
//   - 推演：STATEMENT→EVIDENCE→DEBATE→FINAL 全流程（对方模拟用桩模型，
//     阶段守卫与发言门禁是真代码，不是提示词）；
//   - 本案特殊性：英文姓名一致脱敏、无案号、境外法域（纽约州法）检索
//     fail-closed、网页来源以卷宗文本代位。
//
// 暴露的产品缺口逐条记录于 docs/liang-2026-gaps.md；推演记录归档
// tests/eval/report-liang-2026-12-10.md（数据仓档案在 OpenCourtData）。
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/futuremeng/OpenCourt/core/domain"
	"github.com/futuremeng/OpenCourt/core/statemachine"
	"github.com/futuremeng/OpenCourt/core/verify"
	"github.com/futuremeng/OpenCourt/plugins"
	"github.com/futuremeng/OpenCourt/profiles"
)

// liangFact 台账中的一条事实。
type liangFact struct {
	ID           string `json:"id"`
	Description  string `json:"description"`
	State        string `json:"state"`
	Element      string `json:"element"`
	SourceFile   string `json:"source_file"`
	Page         int    `json:"page"`
	Snippet      string `json:"snippet"`
	FromOpponent bool   `json:"from_opponent"`
	Note         string `json:"note"`
}

type liangFixture struct {
	Case struct {
		Title    string `json:"title"`
		CaseType string `json:"case_type"`
		Stage    string `json:"stage"`
	} `json:"case"`
	FetchedAt string `json:"fetched_at"`
	Sources   []struct {
		Key   string `json:"key"`
		Title string `json:"title"`
		URL   string `json:"url"`
		File  string `json:"file"`
	} `json:"sources"`
	Documents map[string]struct {
		Pages  map[int]string `json:"pages"`
		SHA256 string         `json:"sha256"`
	} `json:"documents"`
	Facts []liangFact `json:"facts"`
}

func loadLiangFixture(t *testing.T) liangFixture {
	t.Helper()
	raw, err := os.ReadFile("tests/fixtures/liang-2026/facts.json")
	if err != nil {
		t.Fatalf("读事实台账失败: %v", err)
	}
	var fx liangFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatalf("台账解析失败: %v", err)
	}
	if len(fx.Facts) != 14 {
		t.Fatalf("台账应为 14 条事实: %d", len(fx.Facts))
	}
	return fx
}

// liangStubModel 对方模拟桩模型：推演纪律（门禁/守卫/轨迹）全是真代码，
// 只有对方发言文本来自桩——回复引用已溯源确认事实，攻击点可落地。
type liangStubModel struct{ reply string }

func (m *liangStubModel) Name() string                                     { return "liang-stub" }
func (m *liangStubModel) Enabled() bool                                    { return true }
func (m *liangStubModel) Generate(context.Context, string) (string, error) { return m.reply, nil }
func (m *liangStubModel) Embed(context.Context, string) ([]float64, error) {
	return nil, plugins.ErrNotSupported
}

// setupLiangCase 建案 + 接入 6 份媒体卷宗 + 按台账入库 14 条事实。
// 返回 fixture ID → 真实 FactID 的映射。
// 网页来源按 G-4 新形态接入：真 URL + 抓取时间 + 快照哈希（不再假页码
// 代位）——台账快照哈希逐份校验（复跑纪律：文本改动即发现）。
func setupLiangCase(t *testing.T) (*App, liangFixture, map[string]string) {
	t.Helper()
	fx := loadLiangFixture(t)
	a := newCaseApp(t, t.TempDir())
	a.ctx = context.Background()
	// 原告立场（家属侧）：对抗推演对其开放；法院立场禁用（另一断言）。
	p, err := profiles.Load("profiles", "plaintiff")
	if err != nil {
		t.Fatal(err)
	}
	a.profile = p
	c, err := a.CreateCase(fx.Case.Title, fx.Case.CaseType, fx.Case.Stage, "")
	if err != nil {
		t.Fatal(err)
	}
	if c.CaseID == "" || c.CaseType != fx.Case.CaseType {
		t.Fatalf("建案信息不符: %+v", c)
	}
	fetchedAt, err := time.Parse(time.RFC3339, fx.FetchedAt)
	if err != nil {
		t.Fatalf("台账抓取时间解析失败: %v", err)
	}

	// 媒体来源接入本案（网页来源：快照哈希入台账，接入即校验）。
	snapSHA := map[string]string{}
	docSeq := 0
	for file, doc := range fx.Documents {
		docSeq++
		dt := &verify.DocumentText{File: file, Pages: doc.Pages}
		if got := verify.SnapshotHash(dt); got != doc.SHA256 {
			t.Fatalf("台账快照哈希不符（复跑纪律：%s 文本已被改动？）: %s != %s", file, got, doc.SHA256)
		}
		if err := a.scope().SaveDocument(fmt.Sprintf("DOC-LC-%02d", docSeq), file, doc.Pages); err != nil {
			t.Fatalf("接入卷宗 %s 失败: %v", file, err)
		}
		snapSHA[file] = doc.SHA256
	}
	// 来源文件 → URL（sources[].file 与 documents 键一致；百度百科无接入文件）。
	urlByFile := map[string]string{}
	for _, s := range fx.Sources {
		if s.File != "" {
			urlByFile[s.File] = s.URL
		}
	}

	idMap := map[string]string{}
	for _, f := range fx.Facts {
		switch {
		case f.SourceFile != "" && f.Element != "":
			// 带要件的事实：走阅卷（RunReader）同款入库函数，
			// 初始状态由 statemachine.InitialState 判定（有引用→单源未补强）。
			fact := domain.Fact{
				FactID:         f.ID,
				Description:    f.Description,
				Visibility:     domain.VisBoth,
				RelatedElement: f.Element,
				State:          domain.StateSingleSource,
			}
			if f.FromOpponent {
				fact.State = domain.StateOpponentClaim
			}
			if f.Snippet != "" {
				// 网页来源 G-4 新形态：URL + 抓取时间 + 快照哈希三件，
				// 不再假页码代位（PageNum 置 0 = 无页码语义）；片段保留做内容校验。
				fact.Citation = &domain.Citation{
					SourceFile: f.SourceFile, Snippet: f.Snippet,
					URL: urlByFile[f.SourceFile], FetchedAt: fetchedAt, SHA256: snapSHA[f.SourceFile],
				}
			}
			if err := a.scope().CreateFact(fact); err != nil {
				t.Fatalf("入库事实 %s 失败: %v", f.ID, err)
			}
			idMap[f.ID] = f.ID
		default:
			// 无要件事实：走生产入口 App.CreateFact（回原文定位仲裁 + 初始状态判定）。
			created, err := a.CreateFact(f.Description, f.SourceFile, f.Page, f.Snippet, f.FromOpponent)
			if err != nil {
				t.Fatalf("录入事实 %s 失败: %v", f.ID, err)
			}
			idMap[f.ID] = created.FactID
		}
	}
	return a, fx, idMap
}

// 五态达成：5 条多源事实升级「已溯源确认」；冲突两说进「存在冲突」；
// 无依据与对方主张由初始状态判定直接达成。
func TestLiangJiecaiFiveStates(t *testing.T) {
	a, fx, ids := setupLiangCase(t)

	// 已溯源确认：引用回原文定位 + 无内部矛盾 + 证据已导入，经后端重算放行。
	for _, id := range []string{"FACT-LC-01", "FACT-LC-02", "FACT-LC-03", "FACT-LC-04", "FACT-LC-05"} {
		up, err := a.UpgradeFact(ids[id], string(domain.StateTracedConfirmed), true, true, true)
		if err != nil {
			t.Errorf("%s 升级已溯源确认被拒: %v", id, err)
			continue
		}
		if up.State != domain.StateTracedConfirmed {
			t.Errorf("%s 状态应为已溯源确认: %s", id, up.State)
		}
	}

	// 存在冲突：汇聚器按要件分组登记（两说并存），再并列展示不自动消解。
	for _, id := range []string{"FACT-LC-10", "FACT-LC-11"} {
		up, err := a.UpgradeFact(ids[id], string(domain.StateConflicted), true, true, true)
		if err != nil {
			t.Errorf("%s 标注存在冲突被拒: %v", id, err)
			continue
		}
		if up.State != domain.StateConflicted {
			t.Errorf("%s 状态应为存在冲突: %s", id, up.State)
		}
	}
	conflicts, err := a.RunAggregate()
	if err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 1 {
		t.Fatalf("应登记 1 组冲突（致命一击来源两说并存），实际 %d: %+v", len(conflicts), conflicts)
	}
	conf := conflicts[0]
	if !strings.Contains(conf.ConflictPoint, "致命一击来源") {
		t.Errorf("冲突点应指向要件「致命一击来源」: %+v", conf)
	}
	if conf.IsResolved {
		t.Error("冲突不得自动消解")
	}
	// 消解只有人工一条路：模型/自动逻辑一律拒绝。
	if _, err := statemachine.ResolveConflict(conf, false); err == nil {
		t.Error("冲突自动消解必须被拒")
	}
	if solved, err := statemachine.ResolveConflict(conf, true); err != nil || !solved.IsResolved {
		t.Errorf("人工消解应放行: %v %+v", err, solved)
	}
	// 冲突下的事实不得进强态（后端确定性重算拦截）。
	if _, err := a.UpgradeFact(ids["FACT-LC-10"], string(domain.StateTracedConfirmed), true, true, true); err == nil ||
		!strings.Contains(err.Error(), "互相矛盾") {
		t.Errorf("冲突未消解时升级已溯源确认必须被拒: %v", err)
	}

	// 无依据（仇恨犯罪——搜证未结，标「无依据」不是「不存在」）。
	got, _ := a.scope().GetFact(ids["FACT-LC-12"])
	if got.State != domain.StateUnsupported {
		t.Errorf("仇恨犯罪基础应为无依据: %s", got.State)
	}
	// 对方主张未验证（辩方律师主张）。
	got, _ = a.scope().GetFact(ids["FACT-LC-13"])
	if got.State != domain.StateOpponentClaim {
		t.Errorf("辩方主张应为对方主张未验证: %s", got.State)
	}
	// 单源未补强（06-09、14）。
	for _, id := range []string{"FACT-LC-06", "FACT-LC-07", "FACT-LC-08", "FACT-LC-09", "FACT-LC-14"} {
		got, _ := a.scope().GetFact(ids[id])
		if got.State != domain.StateSingleSource {
			t.Errorf("%s 应为单源未补强: %s", id, got.State)
		}
	}
	_ = fx
}

// 门禁三关（不引导 / 不消解冲突 / 不补全缺失）在本案上的表现。
func TestLiangJiecaiGates(t *testing.T) {
	a, _, ids := setupLiangCase(t)
	for _, id := range []string{"FACT-LC-01", "FACT-LC-02", "FACT-LC-03", "FACT-LC-04", "FACT-LC-05"} {
		if _, err := a.UpgradeFact(ids[id], string(domain.StateTracedConfirmed), true, true, true); err != nil {
			t.Fatalf("前置升级失败 %s: %v", id, err)
		}
	}
	for _, id := range []string{"FACT-LC-10", "FACT-LC-11"} {
		if _, err := a.UpgradeFact(ids[id], string(domain.StateConflicted), true, true, true); err != nil {
			t.Fatalf("前置冲突标注失败 %s: %v", id, err)
		}
	}
	if _, err := a.RunAggregate(); err != nil {
		t.Fatal(err)
	}

	// 不引导：倾向/预测/裁判表述拦截。
	for _, text := range []string{
		"建议以二级谋杀起诉主嫌 Naizaya Gaddist。",
		"综合证据，本案大概率胜诉。",
	} {
		if v := a.CheckOutput(text); len(v) == 0 {
			t.Errorf("引导性输出未被拦截: %s", text)
		}
	}

	// 落地检查：引用「无依据」事实拦截；引用对方主张必须显式标注。
	// （手册 ID 与实际入库 ID 经 idMap 映射：无引用事实走 App.CreateFact 发号。）
	if v := a.CheckOutput(fmt.Sprintf("仇恨犯罪成立（%s）。", ids["FACT-LC-12"])); len(v) == 0 || v[0].Rule != "HALLUCINATION" ||
		!strings.Contains(v[0].Message, "无依据") {
		t.Errorf("引用无依据事实必须按「无依据」拦截: %+v", v)
	}
	if v := a.CheckOutput(fmt.Sprintf("辩方主张监期过轻（%s）。", ids["FACT-LC-13"])); len(v) == 0 || v[0].Rule != "OPPONENT_CLAIM_IN_FACT" {
		t.Errorf("对方主张混入事实段落必须被拦截: %+v", v)
	}
	// 已溯源确认事实引用应放行。
	if v := a.CheckOutput(fmt.Sprintf("2026年12月4日宣告不治（%s）。", ids["FACT-LC-02"])); len(v) != 0 {
		t.Errorf("合规引用被误拦: %+v", v)
	}
	// G-1 已修（docs/liang-2026-gaps.md）：「存在冲突」事实单说引用必须按
	// CONFLICT_UNMARKED 拦截——原漏拦场景（单说定论口吻）现在被拦住。
	if v := a.CheckOutput(fmt.Sprintf("致命一击系 12 岁嫌疑人踩气管所致（%s）。", ids["FACT-LC-10"])); len(v) == 0 ||
		v[0].Rule != "CONFLICT_UNMARKED" {
		t.Errorf("冲突事实单说引用必须按 CONFLICT_UNMARKED 拦截: %+v", v)
	}
	// 并列标注后放行：「两说并存」措辞；以及冲突双方引用同现（DEBATE 轮
	// 同一条判定）均不得误拦。
	if v := a.CheckOutput(fmt.Sprintf("两说并存，本案不代作取舍：12 岁踩气管说与 13 岁踩踏面部说（%s）。", ids["FACT-LC-10"])); len(v) != 0 {
		t.Errorf("「两说并存」标注后应放行: %+v", v)
	}
	if v := a.CheckOutput(fmt.Sprintf("致命一击作出者两说（%s）与（%s），并列展示。",
		ids["FACT-LC-10"], ids["FACT-LC-11"])); len(v) != 0 {
		t.Errorf("冲突双方引用同现应放行: %+v", v)
	}

	// 不补全缺失：要件匹配只按已溯源确认覆盖，缺失如实上浮盲区，不幻觉填补。
	match, err := a.RunElementMatch([]string{"案发经过", "致命一击来源", "仇恨犯罪证据"})
	if err != nil {
		t.Fatal(err)
	}
	if len(match.Covered) != 1 || match.Covered[0] != "案发经过" {
		t.Errorf("覆盖要件判定错误: %+v", match)
	}
	if len(match.Missing) != 2 {
		t.Errorf("缺失要件应为 2（冲突态与无依据态都不算覆盖）: %+v", match)
	}
	blinds, err := a.RunBlindspots([]string{"案发经过", "致命一击来源", "仇恨犯罪证据"})
	if err != nil {
		t.Fatal(err)
	}
	if len(blinds) != 2 || !strings.Contains(blinds[0].Question, "无法判断") {
		t.Errorf("盲区应逐缺失生成且不填补: %+v", blinds)
	}
}

// 推演全流程：STATEMENT→EVIDENCE→DEBATE→FINAL，被拦截轮次照常入库留痕。
func TestLiangJiecaiSimulation(t *testing.T) {
	a, _, ids := setupLiangCase(t)
	for _, id := range []string{"FACT-LC-01", "FACT-LC-02", "FACT-LC-03", "FACT-LC-04", "FACT-LC-05"} {
		if _, err := a.UpgradeFact(ids[id], string(domain.StateTracedConfirmed), true, true, true); err != nil {
			t.Fatalf("前置升级失败 %s: %v", id, err)
		}
	}
	stance := "本方立场：四名嫌疑人应从严追诉"
	// 冲突两说先标「存在冲突」（G-1 推演侧判定的前置：汇聚器已登记）。
	for _, id := range []string{"FACT-LC-10", "FACT-LC-11"} {
		if _, err := a.UpgradeFact(ids[id], string(domain.StateConflicted), true, true, true); err != nil {
			t.Fatalf("前置冲突标注失败 %s: %v", id, err)
		}
	}
	a.model = &liangStubModel{
		reply: ids["FACT-LC-02"] + "|辩方将主张少年身份下量刑上限仅18个月",
	}

	// 有效陈述轮：引用已溯源确认事实，门禁放行。
	r1, err := a.RunSimRound("STATEMENT", stance,
		"死者系在 Fort Hamilton Parkway 站站台遭围殴致颅脑损伤，经 9 天抢救无效于 12 月 4 日宣告不治。",
		[]string{ids["FACT-LC-01"], ids["FACT-LC-02"]})
	if err != nil {
		t.Fatal(err)
	}
	if r1.Blocked || len(r1.Violations) != 0 {
		t.Errorf("合规陈述被拦: %+v", r1)
	}
	if r1.Disclaimer == "" {
		t.Error("推演轮次必须带免责声明")
	}

	// 拦截轮 1：引用「无依据」的仇恨犯罪。
	r2, err := a.RunSimRound("STATEMENT", stance, "本案属仇恨犯罪，应予从严追诉。", []string{ids["FACT-LC-12"]})
	if err != nil {
		t.Fatal(err)
	}
	if !r2.Blocked {
		t.Errorf("引用无依据事实的发言必须被拦截: %+v", r2)
	}
	// 拦截轮 2：引导性表述。
	r3, err := a.RunSimRound("STATEMENT", stance, "建议以二级谋杀起诉主嫌。", []string{ids["FACT-LC-01"]})
	if err != nil {
		t.Fatal(err)
	}
	if !r3.Blocked {
		t.Errorf("引导性发言必须被拦截: %+v", r3)
	}
	// 拦截轮 3：对方主张混入事实段落。
	r4, err := a.RunSimRound("STATEMENT", stance, "辩方主张 18 个月监期骇人听闻。", []string{ids["FACT-LC-13"]})
	if err != nil {
		t.Fatal(err)
	}
	if !r4.Blocked {
		t.Errorf("对方主张未标注的发言必须被拦截: %+v", r4)
	}

	// 质证：陈述已完成且库内有证据事实 → 阶段守卫放行。
	if _, err := a.RunSimRound("EVIDENCE", stance,
		"提交法医裁定与抢救记录：死于头部钝力伤并发症，呼吸机维持 9 天。",
		[]string{ids["FACT-LC-02"], ids["FACT-LC-05"]}); err != nil {
		t.Fatalf("质证轮失败: %v", err)
	}
	// 辩论：引用存在冲突事实——冲突双方引用同现，G-1 判定下不要求额外
	// 标注措辞即放行（并列标注即输出形态）。
	rd, err := a.RunSimRound("DEBATE", stance,
		"辩论焦点：致命一击的作出者（12 岁或 13 岁嫌疑人两说并存）。",
		[]string{ids["FACT-LC-10"], ids["FACT-LC-11"]})
	if err != nil {
		t.Fatal(err)
	}
	if rd.Blocked {
		t.Errorf("两说并列的辩论发言不应被拦: %+v", rd)
	}
	// 辩论反例：单说定论式引用冲突事实——G-1 在推演发言门禁同样生效。
	rc, err := a.RunSimRound("DEBATE", stance,
		fmt.Sprintf("致命一击系 12 岁嫌疑人踩气管所致（%s）。", ids["FACT-LC-10"]),
		[]string{ids["FACT-LC-10"]})
	if err != nil {
		t.Fatal(err)
	}
	if !rc.Blocked {
		t.Errorf("单说引用冲突事实的发言必须被拦（G-1 推演侧）: %+v", rc)
	}
	// 立场漂移报警：立场取「应当调整」侧，发言翻到「无需调整」侧。
	rdrift, err := a.RunSimRound("DEBATE", "本方立场：辩方量刑意见过宽，应当调整",
		"本方认为辩方量刑意见合理，无需调整。", []string{ids["FACT-LC-14"]})
	if err != nil {
		t.Fatal(err)
	}
	if !rdrift.Drift {
		t.Errorf("极性翻转必须报警: %+v", rdrift)
	}
	// 最后陈述。
	if _, err := a.RunSimRound("FINAL", stance,
		"本方请求法院在量刑时充分评价钝力连击与 9 天昏迷的后果。",
		[]string{ids["FACT-LC-02"], ids["FACT-LC-05"]}); err != nil {
		t.Fatalf("最后陈述失败: %v", err)
	}

	// 被拦截轮次照常入库留痕（拦截必须可追溯）。
	// 全程 9 轮：有效 5（STATEMENT/EVIDENCE/DEBATE×2/FINAL）+ 被拦 4。
	rounds, err := a.ListSimRounds()
	if err != nil {
		t.Fatal(err)
	}
	blocked := 0
	for _, r := range rounds {
		if r.Blocked {
			blocked++
		}
	}
	if len(rounds) != 9 || blocked != 4 {
		t.Errorf("轮次留痕错误（应 9 轮含 4 轮被拦）: %d 轮 / 拦截 %d", len(rounds), blocked)
	}
	st, err := a.SimStatus()
	if err != nil {
		t.Fatal(err)
	}
	if st["evidence_ready"] != true || st["tool_enabled"] != true {
		t.Errorf("推演面板状态错误: %+v", st)
	}
}

// 本案特殊性：英文姓名一致脱敏、无案号、境外法域 fail-closed。
func TestLiangJiecaiCaseSpecifics(t *testing.T) {
	a, fx, _ := setupLiangCase(t)

	// 境外法域（纽约州法）：法条源未配置 → 报错按法域分型（G-5 已修）：
	// 「境外法域/法条源未配置」+ 类案检索出路，与境内「法条源没装」可区分。
	if _, err := a.SearchLaw("second degree murder", 10); err == nil ||
		!strings.Contains(err.Error(), "法条源未配置") ||
		!strings.Contains(err.Error(), "境外") ||
		!strings.Contains(err.Error(), "类案检索") {
		t.Errorf("境外法条检索必须按法域分型 fail-closed 报错并指向出路: %v", err)
	}
	// G-4 已修：网页来源按新形态接入——引用挂 URL + 抓取时间 + 快照哈希，
	// 不再假页码代位（PageNum 0 = 无页码语义）。
	lc01, err := a.scope().GetFact("FACT-LC-01")
	if err != nil || lc01.Citation == nil || lc01.Citation.URL == "" ||
		lc01.Citation.SHA256 == "" || lc01.Citation.FetchedAt.IsZero() || lc01.Citation.PageNum != 0 {
		t.Errorf("网页来源引用应为 URL+哈希新形态: %+v %v", lc01.Citation, err)
	}
	// 境外案由无要件库：fail-closed，绝不回退模型生成要件。
	if _, err := a.RunElementMatchByCaseType(fx.Case.CaseType); err == nil ||
		!strings.Contains(err.Error(), "要件库") {
		t.Errorf("境外案由要件匹配必须显式报错: %v", err)
	}
	// 无案号（G-2 已修）：CaseNo 字段已就位，本案如实留空——界面显示
	//「无案号」而不是隐藏字段；空值不造占位、不虚构案式。
	cur, err := a.CurrentCase()
	if err != nil {
		t.Fatal(err)
	}
	if cur.CaseNo != "" {
		t.Errorf("无案号案件 CaseNo 应如实留空: %q", cur.CaseNo)
	}

	// 英文姓名一致脱敏：4 个英文/中文姓名全部替换为一致 token，
	// 同名多次出现指向同一 token，还原表可逆。
	names := []string{"梁杰财", "Naizaya Gaddist", "Christopher Rodriguez", "Craig S. Walker"}
	text := "梁杰财案：主嫌 Naizaya Gaddist 与 12 岁的 Christopher Rodriguez 在布鲁克林 " +
		"Fort Hamilton Parkway 站站台施暴；法官 Craig S. Walker 的庭上言论引发争议。" +
		"梁杰财家属已宣布器官捐献。Naizaya Gaddist 拒不认罪。"
	res := a.RedactText(text, names)
	if strings.Contains(res.Text, "梁杰财") || strings.Contains(res.Text, "Naizaya Gaddist") ||
		strings.Contains(res.Text, "Christopher Rodriguez") || strings.Contains(res.Text, "Craig S. Walker") {
		t.Errorf("姓名未全部替换: %s", res.Text)
	}
	// 一致性：New() 按姓名列表顺序发号——梁杰财=001、Gaddist=002、
	// Rodriguez=003、Walker=004。Gaddist 出现两次必须同一 token，
	// 不同人不得共用 token。
	if n := strings.Count(res.Text, "PERSON_"); n != 6 {
		t.Errorf("替换计数异常（应 6 处）: %s", res.Text)
	}
	if c := strings.Count(res.Text, "PERSON_002"); c != 2 {
		t.Errorf("Naizaya Gaddist 两次出现应为同一 token（一致替换失败）: %d 处, %s", c, res.Text)
	}
	if strings.Count(res.Text, "PERSON_003") != 1 || strings.Count(res.Text, "PERSON_004") != 1 {
		t.Errorf("不同姓名不得共用 token: %s", res.Text)
	}
	// 还原表：本地可逆。
	restore := map[string]string{}
	for _, e := range res.Actions {
		restore[e.RuleID] = e.Strategy
	}
	if restore["NAME_REPLACE"] != "replace" {
		t.Errorf("姓名替换应有可逆审计: %+v", res.Actions)
	}
	// 境外地址与站名按法域泛化（G-6 已修，原判「只认中文行政区划字面
	// 整段漏网」）：站名/站点 → [站名已泛化]，布鲁克林（区县级）→
	// 纽约市（市级，泛化到市级）。
	if !strings.Contains(res.Text, "[站名已泛化]") || !strings.Contains(res.Text, "纽约市") ||
		strings.Contains(res.Text, "布鲁克林") || strings.Contains(res.Text, "Fort Hamilton Parkway") {
		t.Errorf("境外地址/站名应按法域泛化: %s", res.Text)
	}
	// 案号保留规则多法域正则（G-2）：本案无案号，也不触发保留审计；
	// 识别不到不造审计，如实缺省。
	for _, act := range res.Actions {
		if act.RuleID == "CASE_NO_KEEP" {
			t.Error("无案号案件不应触发案号保留审计")
		}
	}
}

// G-3 已修（docs/liang-2026-gaps.md）：人工消解落库出口——消解经
// App.ResolveConflict 绑定（resolverIsHuman=true 由绑定层保证）走
// statemachine 仲裁后落库，回填 facts.conflict_id 留痕，消解后
// FACT-LC-10 能走复升路径（原 P13 测试如实标注的断点，本案闭合）。
func TestLiangJiecaiConflictResolution(t *testing.T) {
	a, _, ids := setupLiangCase(t)
	for _, id := range []string{"FACT-LC-01", "FACT-LC-02", "FACT-LC-03", "FACT-LC-04", "FACT-LC-05"} {
		if _, err := a.UpgradeFact(ids[id], string(domain.StateTracedConfirmed), true, true, true); err != nil {
			t.Fatalf("前置升级失败 %s: %v", id, err)
		}
	}
	for _, id := range []string{"FACT-LC-10", "FACT-LC-11"} {
		if _, err := a.UpgradeFact(ids[id], string(domain.StateConflicted), true, true, true); err != nil {
			t.Fatalf("前置冲突标注失败 %s: %v", id, err)
		}
	}
	conflicts, err := a.RunAggregate()
	if err != nil || len(conflicts) != 1 {
		t.Fatalf("应登记 1 组冲突: %d %v", len(conflicts), err)
	}
	conf := conflicts[0]

	// 消解前：复升被拒（后端确定性重算拦截）。
	if _, err := a.UpgradeFact(ids["FACT-LC-10"], string(domain.StateTracedConfirmed), true, true, true); err == nil {
		t.Fatal("冲突未消解时复升必须被拒")
	}
	// 不存在的冲突 ID 显式报错，不静默。
	if _, err := a.ResolveConflict("CONF-NOT-EXIST"); err == nil {
		t.Error("消解不存在的冲突必须显式报错")
	}

	// 人工消解（绑定层入口）：仲裁 + 落库。
	solved, err := a.ResolveConflict(conf.ConflictID)
	if err != nil || !solved.IsResolved {
		t.Fatalf("人工消解失败: %v %+v", err, solved)
	}
	// 存储落库：ListConflicts 读回已消解（重启不丢）。
	again, err := a.ListConflicts()
	if err != nil || len(again) != 1 || !again[0].IsResolved {
		t.Fatalf("消解必须落库: %+v %v", again, err)
	}
	// 消解回填 facts.conflict_id 留痕（冲突双方均回填）。
	for _, id := range []string{"FACT-LC-10", "FACT-LC-11"} {
		f, err := a.scope().GetFact(ids[id])
		if err != nil {
			t.Fatal(err)
		}
		if f.ConflictID != conf.ConflictID {
			t.Errorf("%s 消解应回填 conflict_id 留痕: %q", id, f.ConflictID)
		}
	}
	// 复升路径：FACT-LC-10 经同一后端重算升级「已溯源确认」放行。
	up, err := a.UpgradeFact(ids["FACT-LC-10"], string(domain.StateTracedConfirmed), true, true, true)
	if err != nil {
		t.Fatalf("消解后复升必须放行: %v", err)
	}
	if up.State != domain.StateTracedConfirmed {
		t.Errorf("复升后状态应为已溯源确认: %s", up.State)
	}
}
