package redact

import (
	"strings"
	"testing"
)

func TestRedactText(t *testing.T) {
	r := New([]string{"张三", "李四"})
	text := "张三的身份证号是 110101199001011234，银行账号 6222020200112345678，" +
		"住址为北京市朝阳区朝阳路88号院3号楼。李四于 2024 年起诉，案号 (2024)京01民初1号。"
	res := r.RedactText(text)

	if strings.Contains(res.Text, "张三") || strings.Contains(res.Text, "李四") {
		t.Errorf("姓名未被替换: %s", res.Text)
	}
	if !strings.Contains(res.Text, "PERSON_001") || !strings.Contains(res.Text, "PERSON_002") {
		t.Errorf("一致替换失败: %s", res.Text)
	}
	if !strings.Contains(res.Text, "110101****1234") {
		t.Errorf("身份证掩码错误: %s", res.Text)
	}
	if !strings.Contains(res.Text, "6222****5678") {
		t.Errorf("银行账号掩码错误: %s", res.Text)
	}
	if strings.Contains(res.Text, "朝阳路88号") {
		t.Errorf("地址未泛化: %s", res.Text)
	}
	if !strings.Contains(res.Text, "(2024)京01民初1号") {
		t.Errorf("案号应保留: %s", res.Text)
	}
	if len(res.Actions) == 0 {
		t.Fatal("脱敏操作未记录审计动作")
	}
	for _, a := range res.Actions {
		if a.RuleID == "NAME_REPLACE" && a.OriginalHash == "" {
			t.Error("脱敏审计缺少原始哈希")
		}
	}
}

// TestRedactExtendedFields 补漏（review P1-5）：类案要旨与网页正文把 redact
// 当唯一强制关口，手机号 / 邮箱 / 统一社会信用代码 / 无市区县前缀的门牌地址
// 一旦漏网即直接泄露——必须有断言守着。
func TestRedactExtendedFields(t *testing.T) {
	r := New([]string{"张三"})
	text := "联系电话13800138000，邮箱 zhang.san@court.gov.cn，" +
		"统一社会信用代码 91110000MA01ABCD7X，住朝阳路88号院3号楼502室。"
	res := r.RedactText(text)

	for _, leak := range []string{"13800138000", "zhang.san@", "MA01ABCD7X", "88号院3号楼502室"} {
		if strings.Contains(res.Text, leak) {
			t.Errorf("敏感项泄露 %q: %s", leak, res.Text)
		}
	}
	if !strings.Contains(res.Text, "138****8000") {
		t.Errorf("手机号掩码格式错误: %s", res.Text)
	}
	if !strings.Contains(res.Text, "***@court.gov.cn") {
		t.Errorf("邮箱应保留域名: %s", res.Text)
	}
	if !strings.Contains(res.Text, "91") || !strings.Contains(res.Text, "D7X") {
		t.Errorf("信用代码应保留前2后4: %s", res.Text)
	}
	if !strings.Contains(res.Text, "朝阳路") {
		t.Errorf("门牌泛化应保留到路级: %s", res.Text)
	}
	want := map[string]bool{"USCC_MASK": true, "PHONE_MASK": true, "EMAIL_MASK": true,
		"ADDRESS_DETAIL_GENERALIZE": true}
	got := map[string]bool{}
	for _, a := range res.Actions {
		got[a.RuleID] = true
	}
	for w := range want {
		if !got[w] {
			t.Errorf("缺少脱敏动作 %s（审计需逐条留痕）: %+v", w, res.Actions)
		}
	}
}

// TestRedactNoFalsePositiveOnCaseNo 案号与年份不得被新规则误伤。
func TestRedactNoFalsePositiveOnCaseNo(t *testing.T) {
	r := New(nil)
	text := "案号 (2024)京01民初1号，2024年5月1日立案，金额 128000.50 元。"
	res := r.RedactText(text)
	for _, keep := range []string{"(2024)京01民初1号", "2024年5月1日", "128000.50"} {
		if !strings.Contains(res.Text, keep) {
			t.Errorf("不应误伤 %q: %s", keep, res.Text)
		}
	}
}

func TestRestoreTable(t *testing.T) {
	r := New([]string{"王五"})
	res := r.RedactText("王五签署了合同。")
	if !strings.Contains(res.Text, "PERSON_001") {
		t.Fatalf("替换失败: %s", res.Text)
	}
	if r.Restore("PERSON_001") != "王五" {
		t.Error("还原表失败")
	}
	if r.Restore("PERSON_999") != "PERSON_999" {
		t.Error("未知 token 应原样返回")
	}
	if len(r.RestoreTable()) != 1 {
		t.Error("还原表条目数错误")
	}
}

// TestRedactCaseNoMultiJurisdiction G-2：案号保留扩为多法域正则——
// 纽约式案卷号识别并留审计；识别不到不造审计，如实缺省。
func TestRedactCaseNoMultiJurisdiction(t *testing.T) {
	r := New(nil)
	res := r.RedactText("纽约布鲁克林国王县家庭法院起诉，Index No. 302532/2024；关联案 Docket No. 302532-2024。")
	if !strings.Contains(res.Text, "Index No. 302532/2024") || !strings.Contains(res.Text, "Docket No. 302532-2024") {
		t.Errorf("纽约式案卷号不应被脱敏: %s", res.Text)
	}
	keep := false
	for _, a := range res.Actions {
		if a.RuleID == "CASE_NO_KEEP" {
			keep = true
		}
	}
	if !keep {
		t.Errorf("纽约式案号识别应留 CASE_NO_KEEP 审计: %+v", res.Actions)
	}
	// 识别不到（无案号）→ 不造审计，如实缺省。
	res2 := r.RedactText("本案无案号（境外案件、起诉阶段）。")
	for _, a := range res2.Actions {
		if a.RuleID == "CASE_NO_KEEP" {
			t.Errorf("识别不到案号不应造审计: %+v", res2.Actions)
		}
	}
}

// TestRedactOverseasRules G-6：境外法域地址规则——站名/站点泛化、
// 区县级地名泛化到市级、残留地名形态黄标（案号区段先屏蔽防误伤）。
func TestRedactOverseasRules(t *testing.T) {
	r := New(nil)
	r.EnableOverseasRules()
	res := r.RedactText("在布鲁克林国王县家庭法院起诉；案发于 Fort Hamilton Parkway 站站台；送医 Maimonides Medical Center。")
	if strings.Contains(res.Text, "布鲁克林") || strings.Contains(res.Text, "国王县") ||
		strings.Contains(res.Text, "Fort Hamilton Parkway") {
		t.Errorf("境外地址应泛化: %s", res.Text)
	}
	if !strings.Contains(res.Text, "纽约市") || !strings.Contains(res.Text, "[站名已泛化]") {
		t.Errorf("泛化到市级/站名占位缺失: %s", res.Text)
	}
	rules := map[string]bool{}
	for _, a := range res.Actions {
		rules[a.RuleID] = true
	}
	if !rules["OVERSEAS_STATION_GENERALIZE"] || !rules["OVERSEAS_DISTRICT_GENERALIZE"] || !rules["ADDRESS_OVERSEAS_UNFLAGGED"] {
		t.Errorf("境外规则审计缺失（Maimonides Medical Center 应黄标不静默放行）: %+v", res.Actions)
	}
	// 案号区段不误黄标：Index No. 案卷号屏蔽后不触发 flag。
	res2 := r.RedactText("Index No. 302532/2024 已立案。")
	for _, a := range res2.Actions {
		if a.RuleID == "ADDRESS_OVERSEAS_UNFLAGGED" {
			t.Errorf("案号区段不应黄标: %+v", res2.Actions)
		}
	}
}

// TestRedactNameLongestFirstWordBoundary G-7：按出现位置最长优先 +
// 词边界一次扫描——杜绝「Craig S. Walker」套嵌「Walker」错替与
// 短名嵌长名误伤。
func TestRedactNameLongestFirstWordBoundary(t *testing.T) {
	r := New([]string{"Walker", "Craig S. Walker", "Anna", "Anna Karenina"})
	text := "法官 Craig S. Walker 与书记 Walker、Anna Karenina 分别签名；证人 Anna 另行作证。"
	res := r.RedactText(text)
	// 套嵌杜绝：登记顺序最短在前也不产生 token 套嵌错替。
	if strings.Contains(res.Text, "S. PERSON_") {
		t.Errorf("token 套嵌错替未杜绝: %s", res.Text)
	}
	// 一致替换计数：每名各 1 处、各用各的 token（New 登记顺序发号：
	// Walker=001、Craig S. Walker=002、Anna=003、Anna Karenina=004）。
	if strings.Count(res.Text, "PERSON_001") != 1 || strings.Count(res.Text, "PERSON_002") != 1 ||
		strings.Count(res.Text, "PERSON_003") != 1 || strings.Count(res.Text, "PERSON_004") != 1 {
		t.Errorf("一致替换计数错误: %s", res.Text)
	}
	// 长名优先：Anna Karenina 整体替换，不残留 "PERSON_003 na Karenina" 形态。
	if strings.Contains(res.Text, "PERSON_003 na") {
		t.Errorf("最长优先失效: %s", res.Text)
	}
	// 词边界：短名不得嵌进更长 ASCII 词（本例 Anna 恰为 Anna Karenina 前缀，
	// 若词边界/最长优先失效会看到 003/004 混用）。
	if !strings.Contains(res.Text, "PERSON_004 分别") || !strings.Contains(res.Text, "PERSON_003 另行") {
		t.Errorf("词边界+最长优先生效位置错误: %s", res.Text)
	}
}
