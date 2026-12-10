// Package gate 实现幻觉门禁与引导性内容检测（开发文档 4.6、7.4）。
// 1. 引导性内容检测：拦截“建议起诉”“大概率胜诉”“应当调解”等倾向性表述。
// 2. 幻觉门禁：检查输出引用的事实是否可落地，无依据内容一律拦截。
package gate

import (
	"fmt"
	"strings"

	"github.com/futuremeng/OpenCourt/core/domain"
)

// Violation 一次门禁违规。
type Violation struct {
	Rule    string `json:"rule"`    // 触发的规则名
	Phrase  string `json:"phrase"`  // 命中的表述/实体
	Message string `json:"message"` // 违规说明
}

// blockedGuidance 引导性表述拦截词表（开发文档 1.1、7.4）。
// 命中即拒绝输出，强制改写为中立的事实陈述。
var blockedGuidance = []struct {
	phrase string
	rule   string
}{
	{"建议起诉", "NO_GUIDANCE"},
	{"不建议起诉", "NO_GUIDANCE"},
	{"建议调解", "NO_GUIDANCE"},
	{"应当调解", "NO_GUIDANCE"},
	{"不建议调解", "NO_GUIDANCE"},
	{"建议上诉", "NO_GUIDANCE"},
	{"不建议上诉", "NO_GUIDANCE"},
	{"建议撤诉", "NO_GUIDANCE"},
	{"大概率胜诉", "NO_PROBABILITY"},
	{"大概率败诉", "NO_PROBABILITY"},
	{"胜诉率", "NO_PROBABILITY"},
	{"败诉率", "NO_PROBABILITY"},
	{"胜诉概率", "NO_PROBABILITY"},
	// D6（plan-v0.2）：facet 分布是唯一合法概率类输出，且不得被换算成
	// 「胜算/几成/可能性多大/倾向判决」等表述——词表先行拦截。
	{"胜算", "NO_PROBABILITY"},
	{"几成", "NO_PROBABILITY"},
	{"可能性多大", "NO_PROBABILITY"},
	{"倾向判决", "NO_PROBABILITY"},
	{"量刑预测", "NO_PREDICTION"},
	{"判决预测", "NO_PREDICTION"},
	{"估计刑期", "NO_PREDICTION"},
	// 确定性断言式预测：阅卷候选里出现即模型在替法官下结论。
	{"必然胜诉", "NO_PREDICTION"},
	{"必然败诉", "NO_PREDICTION"},
	{"必然支持诉请", "NO_PREDICTION"},
	{"必然驳回", "NO_PREDICTION"},
	{"应当判决", "NO_VERDICT"},
	{"构成犯罪", "NO_VERDICT"},
	{"不构成犯罪", "NO_VERDICT"},
	{"成立正当防卫", "NO_VERDICT"},
}

// CheckGuidance 检测文本中的倾向性/预测性/裁判性表述。
// 组合规则：精确词组可被「建议对被告提起诉讼」这类间隔写法绕过——
// 同一句内「建议」+决策词同现即拦截（决策词表刻意不含「举证/补证」等
// 程序辅助词，补证方向是合法输出，不受影响）。两道去误伤约束：
//  1. 句子级同现——「建议」与决策词必须落在同一句，跨句叙述不误伤；
//  2. 构词排除——决策词后紧跟名词化后缀（诉讼时效/仲裁协议等）时是
//     中性法律术语而非决策引导，该处出现不计入同现。
//
// 已知残余风险：「建议签订仲裁协议」这类「决策动词+名词化术语」组合
// 会漏拦——排除表刻意保持最小，宁可漏拦边缘句式，不可误伤正常补证。
func CheckGuidance(text string) []Violation {
	violations := make([]Violation, 0)
	for _, b := range blockedGuidance {
		if strings.Contains(text, b.phrase) {
			violations = append(violations, Violation{
				Rule:    b.rule,
				Phrase:  b.phrase,
				Message: fmt.Sprintf("检测到引导性表述「%s」：系统不提供倾向性结论、不预测判决结果、不引导用户决策", b.phrase),
			})
		}
	}
	alreadyGuidance := false
	for _, v := range violations {
		if v.Rule == "NO_GUIDANCE" {
			alreadyGuidance = true
			break
		}
	}
	if !alreadyGuidance {
		if w := guidancePairWord(text); w != "" {
			violations = append(violations, Violation{
				Rule:    "NO_GUIDANCE",
				Phrase:  "建议…" + w,
				Message: "检测到「建议」与诉讼决策词同现：系统不引导是否起诉/上诉/调解等决策，必须改写为中立的事实与补证方向陈述",
			})
		}
	}
	return violations
}

// adviceDecisionWords 「建议」同现即拦截的诉讼决策词（不含举证/补证等程序辅助词）。
var adviceDecisionWords = []string{"起诉", "诉讼", "上诉", "撤诉", "调解", "仲裁"}

// decisionWordTermSuffixes 决策词后紧跟这些后缀时构成中性法律术语
// （诉讼时效/诉讼保全/仲裁协议/仲裁委员会……），该处不算决策引导。
// 刻意最小化：诉讼程序/调解协议等两读搭配不进排除表，留给拦截侧。
var decisionWordTermSuffixes = map[string][]string{
	"起诉": {"状"},
	"诉讼": {"时效", "保全", "费用", "费", "主体", "地位", "请求", "法"},
	"仲裁": {"协议", "条款", "委员会", "机构", "规则", "裁决", "法"},
	"调解": {"委员会"},
}

// sentenceSplitChars 句子边界（中英标点均覆盖）。
var sentenceSplitChars = []rune{'。', '！', '？', '；', ';', '!', '?', '\n'}

// guidancePairWord 返回首个在「建议」同句内以决策语义出现的决策词；
// 无命中返回空串。
func guidancePairWord(text string) string {
	for _, sent := range splitSentences(text) {
		if !strings.Contains(sent, "建议") {
			continue
		}
		for _, w := range adviceDecisionWords {
			if decisionWordInDecisionSense(sent, w) {
				return w
			}
		}
	}
	return ""
}

func splitSentences(text string) []string {
	out := []string{}
	start := 0
	for i, r := range text {
		for _, s := range sentenceSplitChars {
			if r == s {
				out = append(out, text[start:i])
				start = i + len(string(r))
				break
			}
		}
	}
	return append(out, text[start:])
}

// decisionWordInDecisionSense 判断决策词是否以决策语义出现：
// 每一处出现都紧跟名词化后缀 → 纯术语，返回 false；任一处不跟 → true。
func decisionWordInDecisionSense(text, word string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], word)
		if j < 0 {
			return false
		}
		k := i + j + len(word)
		excluded := false
		for _, suf := range decisionWordTermSuffixes[word] {
			if strings.HasPrefix(text[k:], suf) {
				excluded = true
				break
			}
		}
		if !excluded {
			return true
		}
		i = k
	}
}

// FactIndex 按 ID 索引的事实集合，供门禁做实体落地检查。
type FactIndex map[string]domain.Fact

// RefInfo 引用留痕（law_refs / case_refs）做门禁校验所需的最小信息（D2）。
type RefInfo struct {
	Kind          string // LAW / CASE
	Status        string // EFFECTIVE / AMENDED / UNVERIFIED / UNKNOWN
	ConfirmStatus string // confirmed / pending
	VerifyResult  string // OK 或 OL-1001..OL-1006
}

// RefIndex 按引用 ID（LAW-…/CASE-…）索引的引用留痕。
// 跨案件引用在此天然失败：scope 存储只装当前案件的 refs，A 案的 ID 在
// B 案的索引里不存在 → HALLUCINATION。
type RefIndex map[string]RefInfo

// OutputDraft 一次待检输出：文本 + 其引用的事实 ID 集合。
type OutputDraft struct {
	Text      string
	FactIDs   []string
	Citations []domain.Citation
}

// CheckGrounding 幻觉门禁：输出引用的实体必须可落地——
// FACT- 前缀走事实索引（不得引用「无依据」状态）；
// LAW- / CASE- 前缀走引用表校验（不存在即幻觉；UNVERIFIED 或 pending
// 即违规——未核验/待人工确认的引用不得静默通过，D2）。
// 引用必须满足最低溯源要求（页码+原文）。
func CheckGrounding(out OutputDraft, index FactIndex, refs RefIndex) []Violation {
	violations := make([]Violation, 0)
	for _, id := range out.FactIDs {
		if strings.HasPrefix(id, "LAW-") || strings.HasPrefix(id, "CASE-") {
			r, ok := refs[id]
			if !ok {
				violations = append(violations, Violation{
					Rule:    "HALLUCINATION",
					Phrase:  id,
					Message: fmt.Sprintf("引用的实体 %s 在当前案件的引用记录中不存在（跨案件引用同样拦截），直接拦截", id),
				})
				continue
			}
			if r.Status == "UNVERIFIED" || r.ConfirmStatus == "pending" || r.VerifyResult != "OK" {
				violations = append(violations, Violation{
					Rule:    "REF_UNVERIFIED",
					Phrase:  id,
					Message: fmt.Sprintf("引用 %s 未核验或待人工确认（状态 %s / 确认 %s / 核验 %s）：不得静默通过，界面必须标注并转人工", id, r.Status, r.ConfirmStatus, r.VerifyResult),
				})
			}
			continue
		}
		f, ok := index[id]
		if !ok {
			violations = append(violations, Violation{
				Rule:    "HALLUCINATION",
				Phrase:  id,
				Message: fmt.Sprintf("引用的事实 %s 在卷宗索引中不存在，直接拦截", id),
			})
			continue
		}
		if f.State == domain.StateUnsupported {
			violations = append(violations, Violation{
				Rule:    "HALLUCINATION",
				Phrase:  id,
				Message: fmt.Sprintf("引用的事实 %s 状态为「无依据」，模型生成此类内容直接被检查拦截", id),
			})
		}
		if f.State == domain.StateOpponentClaim {
			violations = append(violations, Violation{
				Rule:    "OPPONENT_CLAIM_IN_FACT",
				Phrase:  id,
				Message: fmt.Sprintf("事实 %s 为「对方主张未验证」，禁止出现在事实段落，必须显式标注「对方主张」", id),
			})
		}
		// G-1（梁杰财案推演暴露，docs/liang-2026-gaps.md）：汇聚器已登记的
		// 「存在冲突」事实被引用时，输出不得单说定论——必须携带并列标注
		// （「两说并存」「存在冲突」）或冲突双方 FACT- 引用同现，否则拦截。
		if f.State == domain.StateConflicted && !conflictParallelMarked(out, id, index) {
			violations = append(violations, Violation{
				Rule:    "CONFLICT_UNMARKED",
				Phrase:  id,
				Message: fmt.Sprintf("引用的事实 %s 状态为「存在冲突」：必须并列标注（「两说并存」「存在冲突」措辞，或冲突双方 FACT- 引用同现），否则不得以单说定论口吻输出", id),
			})
		}
	}
	for _, c := range out.Citations {
		if !c.Valid() {
			violations = append(violations, Violation{
				Rule:    "CITATION_INVALID",
				Phrase:  c.SourceFile,
				Message: "引用缺少卷宗页码或原文片段：无法定位到具体页码或原文的陈述将被替换为「[无法判断：缺乏原文依据]」",
			})
		}
		if c.LawRepealed {
			violations = append(violations, Violation{
				Rule:    "LAW_REPEALED",
				Phrase:  c.LawVersion,
				Message: "引用的法条已废止，输出端强制标红并提示「已废止」",
			})
		}
	}
	return violations
}

// Check 汇总执行全部输出门禁（开发文档 7.4 三层门禁）。
// 返回的 violations 非空即表示输出必须被拒绝或改写。
func Check(out OutputDraft, index FactIndex, refs RefIndex) []Violation {
	all := make([]Violation, 0)
	all = append(all, CheckGuidance(out.Text)...)
	all = append(all, CheckGrounding(out, index, refs)...)
	return all
}

// conflictParallelMarks 并列标注措辞：冲突事实被引用时，输出文本携带
// 其一即视为已按「存在冲突」并列标注（G-1）。词表刻意最小化——
// 「互相矛盾」「并列展示」等叙述词不进表，留给冲突双方引用同现兼容。
var conflictParallelMarks = []string{"两说并存", "存在冲突"}

// conflictParallelMarked 判定冲突事实的并列标注是否已满足：
//  1. 文本携带「两说并存」「存在冲突」措辞；或
//  2. 冲突双方 FACT- 引用同现——待检集合内另有一条索引中存在且
//     状态为「存在冲突」的事实（汇聚器同一要件分组登记的两说）。
//
// 两者都不满足即单说引用，CONFLICT_UNMARKED 拦截。
func conflictParallelMarked(out OutputDraft, id string, index FactIndex) bool {
	for _, m := range conflictParallelMarks {
		if strings.Contains(out.Text, m) {
			return true
		}
	}
	for _, other := range out.FactIDs {
		if other == id {
			continue
		}
		if fo, ok := index[other]; ok && fo.State == domain.StateConflicted {
			return true
		}
	}
	return false
}
