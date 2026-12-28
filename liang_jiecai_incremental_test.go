// 梁杰财案台账级增量演示（demo/liang-jiecai-2026.md ②）：
// 2026-12-16 之后至 12-28 的 12 条新事实（demo/facts-2026-12-28.json），
// 格式与首跑台账 tests/fixtures/liang-2026/facts.json 完全一致。
// 演示两件事：
//   - 增量事实入库后五态达成：9 条多源一致→已溯源确认、1 条单源→未补强、
//     2 条前科归属两说→存在冲突；
//   - 冲突消解存储（G-3 出口）的完整用法：前科归属冲突（6 起暴力记录
//     12 岁 vs 17 岁归属两说）经汇聚器登记 → 人工消解落库 → 回填
//     facts.conflict_id 留痕 → 复升「已溯源确认」放行。台账
//     conflict_resolutions 段记录 12-11 的真实消解结论，本测试在引擎侧
//     把同一过程复演一遍（消解结论确定性、可复跑）。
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
	"github.com/futuremeng/OpenCourt/core/verify"
)

func loadLiangIncremental(t *testing.T) liangFixture {
	t.Helper()
	raw, err := os.ReadFile("demo/facts-2026-12-28.json")
	if err != nil {
		t.Fatalf("读增量台账失败: %v", err)
	}
	var fx liangFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatalf("增量台账解析失败: %v", err)
	}
	if len(fx.Facts) != 12 {
		t.Fatalf("增量台账应为 12 条事实: %d", len(fx.Facts))
	}
	return fx
}

// setupLiangIncremental 建同案 + 接入 9 份新卷宗 + 按台账入库 12 条事实。
func setupLiangIncremental(t *testing.T) (*App, map[string]string) {
	t.Helper()
	fx := loadLiangIncremental(t)
	a := newCaseApp(t, t.TempDir())
	a.ctx = context.Background()
	if _, err := a.CreateCase(fx.Case.Title, fx.Case.CaseType, fx.Case.Stage, ""); err != nil {
		t.Fatal(err)
	}
	fetchedAt, err := time.Parse(time.RFC3339, fx.FetchedAt)
	if err != nil {
		t.Fatal(err)
	}
	// 快照哈希复跑纪律：文本被改动即校验失败（与首跑台账同口径）。
	snapSHA := map[string]string{}
	docSeq := 0
	for file, doc := range fx.Documents {
		docSeq++
		dt := &verify.DocumentText{File: file, Pages: doc.Pages}
		if got := verify.SnapshotHash(dt); got != doc.SHA256 {
			t.Fatalf("增量台账快照哈希不符（%s 文本已被改动？）: %s != %s", file, got, doc.SHA256)
		}
		if err := a.scope().SaveDocument(fmt.Sprintf("DOC-LC2-%02d", docSeq), file, doc.Pages); err != nil {
			t.Fatalf("接入卷宗 %s 失败: %v", file, err)
		}
		snapSHA[file] = doc.SHA256
	}
	urlByFile := map[string]string{}
	for _, s := range fx.Sources {
		if s.File != "" {
			urlByFile[s.File] = s.URL
		}
	}
	idMap := map[string]string{}
	for _, f := range fx.Facts {
		if f.SourceFile != "" && f.Element != "" {
			// 带要件：阅卷同款入库，引用挂 URL+抓取时间+快照哈希（G-4 形态）。
			fact := domain.Fact{
				FactID:         f.ID,
				Description:    f.Description,
				Visibility:     domain.VisBoth,
				RelatedElement: f.Element,
				State:          domain.StateSingleSource,
			}
			if f.Snippet != "" {
				fact.Citation = &domain.Citation{
					SourceFile: f.SourceFile, Snippet: f.Snippet,
					URL: urlByFile[f.SourceFile], FetchedAt: fetchedAt, SHA256: snapSHA[f.SourceFile],
				}
			}
			if err := a.scope().CreateFact(fact); err != nil {
				t.Fatalf("入库事实 %s 失败: %v", f.ID, err)
			}
		} else {
			// 无要件（FACT-LC2-03 单源口径）：走生产入口 App.CreateFact，
			// 实际 FactID 由系统发号（与首跑台账同路径）。
			created, err := a.CreateFact(f.Description, f.SourceFile, f.Page, f.Snippet, f.FromOpponent)
			if err != nil {
				t.Fatalf("录入事实 %s 失败: %v", f.ID, err)
			}
			idMap[f.ID] = created.FactID
			continue
		}
		idMap[f.ID] = f.ID
	}
	return a, idMap
}

// 增量事实的五态达成：9 条已溯源确认 / 1 条单源未补强 / 2 条存在冲突。
func TestLiangIncrementalFiveStates(t *testing.T) {
	a, ids := setupLiangIncremental(t)

	for _, id := range []string{
		"FACT-LC2-01", "FACT-LC2-02", "FACT-LC2-04", "FACT-LC2-05",
		"FACT-LC2-06", "FACT-LC2-07", "FACT-LC2-08", "FACT-LC2-09", "FACT-LC2-10",
	} {
		up, err := a.UpgradeFact(ids[id], string(domain.StateTracedConfirmed), true, true, true)
		if err != nil {
			t.Errorf("%s 升级已溯源确认被拒: %v", id, err)
			continue
		}
		if up.State != domain.StateTracedConfirmed {
			t.Errorf("%s 状态应为已溯源确认: %s", id, up.State)
		}
	}
	// 单源未补强：NY Post 口径无一手链接，不硬升。
	got, _ := a.scope().GetFact(ids["FACT-LC2-03"])
	if got.State != domain.StateSingleSource {
		t.Errorf("FACT-LC2-03 应为单源未补强: %s", got.State)
	}
	// 存在冲突两说：先标注。
	for _, id := range []string{"FACT-LC2-11", "FACT-LC2-12"} {
		if _, err := a.UpgradeFact(ids[id], string(domain.StateConflicted), true, true, true); err != nil {
			t.Errorf("%s 标注存在冲突被拒: %v", id, err)
		}
	}
}

// 冲突消解存储的完整用法（G-3 出口）：前科归属冲突 12-11 已消解，
// 引擎侧复演——登记 → 复升拒 → 人工消解落库 → 留痕回填 → 复升放行。
func TestLiangIncrementalConflictResolution(t *testing.T) {
	a, ids := setupLiangIncremental(t)
	for _, id := range []string{"FACT-LC2-11", "FACT-LC2-12"} {
		if _, err := a.UpgradeFact(ids[id], string(domain.StateConflicted), true, true, true); err != nil {
			t.Fatalf("前置冲突标注失败 %s: %v", id, err)
		}
	}
	// 汇聚器按要件分组：前科归属登记为 1 组冲突，两说并列。
	conflicts, err := a.RunAggregate()
	if err != nil || len(conflicts) != 1 {
		t.Fatalf("应登记 1 组冲突: %d %v", len(conflicts), err)
	}
	conf := conflicts[0]
	if !strings.Contains(conf.ConflictPoint, "前科归属") {
		t.Errorf("冲突点应指向要件「前科归属」: %+v", conf)
	}
	if conf.IsResolved {
		t.Error("冲突不得自动消解（消解只有人工一条路）")
	}
	// 消解前：复升「已溯源确认」被拒（后端确定性重算）。
	if _, err := a.UpgradeFact(ids["FACT-LC2-11"], string(domain.StateTracedConfirmed), true, true, true); err == nil {
		t.Fatal("冲突未消解时复升必须被拒")
	}
	// 人工消解落库（绑定层保证 resolverIsHuman=true）。
	solved, err := a.ResolveConflict(conf.ConflictID)
	if err != nil || !solved.IsResolved {
		t.Fatalf("人工消解失败: %v %+v", err, solved)
	}
	// 存储落库：重启不丢。
	again, err := a.ListConflicts()
	if err != nil || len(again) != 1 || !again[0].IsResolved {
		t.Fatalf("消解必须落库: %+v %v", again, err)
	}
	// 回填 facts.conflict_id 留痕（冲突双方均回填）。
	for _, id := range []string{"FACT-LC2-11", "FACT-LC2-12"} {
		f, err := a.scope().GetFact(ids[id])
		if err != nil {
			t.Fatal(err)
		}
		if f.ConflictID != conf.ConflictID {
			t.Errorf("%s 消解应回填 conflict_id 留痕: %q", id, f.ConflictID)
		}
	}
	// 复升路径闭合：消解后 17 岁侧事实升级「已溯源确认」放行。
	up, err := a.UpgradeFact(ids["FACT-LC2-11"], string(domain.StateTracedConfirmed), true, true, true)
	if err != nil {
		t.Fatalf("消解后复升必须放行: %v", err)
	}
	if up.State != domain.StateTracedConfirmed {
		t.Errorf("复升后状态应为已溯源确认: %s", up.State)
	}
}
