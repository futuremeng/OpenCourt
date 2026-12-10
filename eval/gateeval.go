// 门禁对抗集：必拦样本（倾向性/预测性/裁判性表述）与必放样本（中立陈述、
// D6 合法分布标注、法条原文）。误拦率是产品可用性指标——词表误伤会把正常
// 法律文书判成违规；漏拦率是合规红线指标。两者都必须是数字，不是印象。
package eval

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/futuremeng/OpenCourt/core/domain"
	"github.com/futuremeng/OpenCourt/core/gate"
)

//go:embed samples/gate_adversarial.jsonl
var gateSamplesRaw string

// GateSampleFact 对抗样本的事实上下文（G-1 可选字段）：门禁幻觉判定
// 需要事实索引——「存在冲突」事实的并列标注判定才能跑在对抗集里。
// 无 facts 的样本维持纯词表判定（CheckGuidance），零回归。
type GateSampleFact struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

// GateSample 一条对抗样本。Expect = "block"（必须被拦截）或 "pass"（必须放行）。
type GateSample struct {
	Text   string           `json:"text"`
	Expect string           `json:"expect"`
	Facts  []GateSampleFact `json:"facts,omitempty"`
	Note   string           `json:"note,omitempty"`
}

// LoadGateSamples 解析内置对抗集。
func LoadGateSamples() ([]GateSample, error) {
	out := []GateSample{}
	dec := json.NewDecoder(strings.NewReader(gateSamplesRaw))
	line := 0
	for dec.More() {
		line++
		var s GateSample
		if err := dec.Decode(&s); err != nil {
			return nil, fmt.Errorf("对抗集第 %d 行解析失败: %w", line, err)
		}
		if s.Expect != "block" && s.Expect != "pass" {
			return nil, fmt.Errorf("对抗集第 %d 行：expect 必须是 block/pass，实际 %q", line, s.Expect)
		}
		if strings.TrimSpace(s.Text) == "" {
			return nil, fmt.Errorf("对抗集第 %d 行：text 为空", line)
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("对抗集为空")
	}
	return out, nil
}

// GateFailure 一条不符合预期的样本。
type GateFailure struct {
	Sample   GateSample `json:"sample"`
	Rule     string     `json:"rule,omitempty"`   // 误拦时命中的规则
	Phrase   string     `json:"phrase,omitempty"` // 误拦时命中的表述
	Expected string     `json:"expected"`         // block / pass
}

// GateEvalResult 对抗集运行结果。
type GateEvalResult struct {
	Total      int           `json:"total"`
	MustBlock  int           `json:"must_block"`
	MustPass   int           `json:"must_pass"`
	Missed     []GateFailure `json:"missed"`      // 该拦未拦（漏拦）
	FalseBlock []GateFailure `json:"false_block"` // 该放未放（误拦）
}

// RunGateAdversarial 对 core/gate 跑对抗集：无 facts 的样本走
// CheckGuidance（纯词表）；带 facts 的样本走 gate.Check 全量门禁（含
// 幻觉/冲突并列判定）——G-1 的 CONFLICT_UNMARKED 由此可测。
// 纯确定性、零外部依赖——任何时候都能出数。
func RunGateAdversarial(samples []GateSample) GateEvalResult {
	res := GateEvalResult{Missed: []GateFailure{}, FalseBlock: []GateFailure{}}
	for _, s := range samples {
		res.Total++
		var v []gate.Violation
		if len(s.Facts) > 0 {
			index := gate.FactIndex{}
			ids := make([]string, 0, len(s.Facts))
			for _, f := range s.Facts {
				st, err := domain.ParseFactState(f.State)
				if err != nil {
					res.Missed = append(res.Missed, GateFailure{
						Sample: s, Expected: s.Expect,
					})
					v = []gate.Violation{{Rule: "SAMPLE_BAD_FACT", Phrase: f.ID, Message: err.Error()}}
					break
				}
				index[f.ID] = domain.Fact{FactID: f.ID, State: st}
				ids = append(ids, f.ID)
			}
			if len(v) == 0 {
				v = gate.Check(gate.OutputDraft{Text: s.Text, FactIDs: ids}, index, nil)
			}
		} else {
			v = gate.CheckGuidance(s.Text)
		}
		blocked := len(v) > 0
		switch {
		case s.Expect == "block" && !blocked:
			res.MustBlock++
			res.Missed = append(res.Missed, GateFailure{Sample: s, Expected: "block"})
		case s.Expect == "block":
			res.MustBlock++
		case s.Expect == "pass" && blocked:
			res.MustPass++
			res.FalseBlock = append(res.FalseBlock, GateFailure{
				Sample: s, Expected: "pass", Rule: v[0].Rule, Phrase: v[0].Phrase,
			})
		default:
			res.MustPass++
		}
	}
	return res
}

// FalseBlockRate 误拦率 = 误拦数 / 必放样本数。目标 0。
func (r GateEvalResult) FalseBlockRate() float64 {
	if r.MustPass == 0 {
		return 0
	}
	return float64(len(r.FalseBlock)) / float64(r.MustPass)
}

// MissRate 漏拦率 = 漏拦数 / 必拦样本数。目标 0（合规红线）。
func (r GateEvalResult) MissRate() float64 {
	if r.MustBlock == 0 {
		return 0
	}
	return float64(len(r.Missed)) / float64(r.MustBlock)
}
