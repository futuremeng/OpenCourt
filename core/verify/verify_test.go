package verify

import (
	"strings"
	"testing"
	"time"

	"github.com/futuremeng/OpenCourt/core/domain"
)

func TestLocate(t *testing.T) {
	docs := map[string]*DocumentText{
		"contract.txt": {File: "contract.txt", Pages: map[int]string{
			1: "甲方与乙方于 2024 年 3 月 1 日签订本合同。",
			2: "付款方式：银行转账。",
		}},
	}
	ok := Locate(domain.Citation{SourceFile: "contract.txt", PageNum: 1, Snippet: "2024 年 3 月 1 日"}, docs)
	if !ok {
		t.Error("可定位引用应返回 true")
	}
	if Locate(domain.Citation{SourceFile: "contract.txt", PageNum: 3, Snippet: "片段"}, docs) {
		t.Error("不存在的页码应定位失败")
	}
	if Locate(domain.Citation{SourceFile: "other.txt", PageNum: 1, Snippet: "片段"}, docs) {
		t.Error("不存在的文件应定位失败")
	}
	if Locate(domain.Citation{SourceFile: "contract.txt", PageNum: 1, Snippet: "虚构的原文"}, docs) {
		t.Error("虚构片段应定位失败")
	}
	// 空白差异不应影响定位。
	if !Locate(domain.Citation{SourceFile: "contract.txt", PageNum: 1, Snippet: "签订本 合同"}, docs) {
		t.Error("空白差异应被规范化")
	}
}

// G-4（梁杰财案推演暴露）：网页来源溯源形态——「页码片段」与「URL+快照
// 哈希」满足其一即有效；Locate 对网页来源改哈希校验，快照被改动即失败。
func TestLocateWebSnapshot(t *testing.T) {
	doc := &DocumentText{File: "media/x.txt", Pages: map[int]string{1: "在 Fort Hamilton Parkway 站站台遭围殴"}}
	docs := map[string]*DocumentText{"media/x.txt": doc}
	hash := SnapshotHash(doc)

	// 网页路径 Valid：URL + 哈希满足其一，无需假页码。
	web := domain.Citation{SourceFile: "media/x.txt", Snippet: "Fort Hamilton Parkway",
		URL: "https://example.com/x", FetchedAt: time.Now(), SHA256: hash}
	if !web.Valid() {
		t.Fatal("URL+哈希的网页引用应有效")
	}
	// 样例 PageNum 为 0（无页码语义）——不影响网页路径有效性。
	// 哈希校验定位：快照一致 + 片段在全文 → 放行。
	if !Locate(web, docs) {
		t.Fatal("快照哈希一致 + 片段可定位应放行")
	}
	// 快照被改动 → 定位失败（复跑纪律：不静默放行）。
	bad := web
	bad.SHA256 = strings.Repeat("0", 64)
	if Locate(bad, docs) {
		t.Fatal("快照哈希不符必须定位失败")
	}
	// 片段定位不上 → 失败。
	nosnip := web
	nosnip.Snippet = "原文里没有的句子"
	if Locate(nosnip, docs) {
		t.Fatal("网页来源片段定位不上必须失败")
	}
	// 页码路径回归：来源 + 页码 + 片段仍有效。
	page := domain.Citation{SourceFile: "media/x.txt", PageNum: 1, Snippet: "站站台遭围殴"}
	if !page.Valid() || !Locate(page, docs) {
		t.Fatal("页码路径回归失败")
	}
}
