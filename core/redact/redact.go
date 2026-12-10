// Package redact 实现入库前强制脱敏（开发文档 4.2、7.3）。
// 支持一致替换（姓名→PERSON_001，附本地还原表）与不可逆脱敏（证件号/账号掩码、
// 地址泛化）。案号按文档要求保留。所有脱敏操作交由调用方写入 core/audit。
package redact

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Action 一次脱敏操作记录（审计用，含原始哈希、规则ID、时间戳）。
type Action struct {
	RuleID       string    `json:"rule_id"`
	OriginalHash string    `json:"original_hash"`
	Strategy     string    `json:"strategy"` // replace / mask / generalize / keep
	Restorable   bool      `json:"restorable"`
	Timestamp    time.Time `json:"timestamp"`
}

// Result 脱敏结果。
type Result struct {
	Text    string   `json:"text"`
	Actions []Action `json:"actions"`
}

// RestoreEntry 还原表条目（仅本地保存，授权用户在特定场景下还原）。
type RestoreEntry struct {
	Token    string `json:"token"`
	Original string `json:"original"`
}

var (
	reIDCard   = regexp.MustCompile(`\b\d{17}[\dXx]\b|\b\d{15}\b`)
	reBankCard = regexp.MustCompile(`\b\d{15,19}\b`)
	// 手机号（11 位）：卷宗与网页正文里最常见的直接标识符之一，
	// 15–19 位的卡号规则覆盖不到，必须单列。
	rePhone = regexp.MustCompile(`\b1[3-9]\d{9}\b`)
	// 统一社会信用代码（18 位，字符集排除 I/O/Z/S/V/U 易混字母）。
	reUSCC = regexp.MustCompile(`\b[0-9A-HJ-NP-RTUWXY]{2}\d{6}[0-9A-HJ-NP-RTUWXY]{10}\b`)
	// 邮箱：保留域名（机构归属常是必要信息），本地部分一律抹掉。
	reEmail = regexp.MustCompile(`\b[A-Za-z0-9._%+\-]+@([A-Za-z0-9.\-]+\.[A-Za-z]{2,})\b`)
	// 地址泛化：截取到首个 市/区/县 为止。
	reAddress = regexp.MustCompile(`([\p{Han}]{2,12}?(?:市|区|县))[\p{Han}0-9a-zA-Z\-—_（）()]{0,40}`)
	// 案号保留（多法域正则，G-2）：中式案式「（2024）京01民初1号」与
	// 纽约式案卷号「Index No. 302532/2024」「Docket No. …」等照录不脱敏。
	// 识别不到不造审计——「无案号」如实缺省，不虚构占位案式。
	reCaseNoCN = regexp.MustCompile(`(?:（\d{4}）|\(\d{4}\)|〔\d{4}〕)[0-9A-Za-z\p{Han}]{1,24}号`)
	// 境外案式（纽约式案卷号）：App 据此判定境外法域（G-5 报错分型 /
	// G-6 境外地址规则共用）。
	reCaseNoForeign = regexp.MustCompile(
		`(?i:[Ii]ndex\s+[Nn]o\.?\s*\d{1,9}[/0-9A-Za-z\-]{0,12})` +
			`|(?i:[Dd]ocket\s+[Nn]o\.?\s*[0-9A-Za-z/\-]{1,20})`)
	reCaseNo = regexp.MustCompile(reCaseNoCN.String() + `|` + reCaseNoForeign.String())

	// 境外站名/站点形态（G-6）：英文多词专名 + Station/Terminal，或
	// 任意词后跟「站」（含「站站台」形态整段吞并）——泛化后不再带
	// 街道级语义。
	reOverseasStation = regexp.MustCompile(
		`\b[A-Z][A-Za-z0-9.'-]*(?:\s[A-Z][A-Za-z0-9.'-]*){0,4}\s(?:Station|Terminal)\b` +
			`|\b[A-Z][A-Za-z0-9.'-]*(?:\s[A-Z][A-Za-z0-9.'-]*){0,4}\s站{1,2}台?`)
	// 残留境外地名启发式：连续 2+ 个首字母大写、至少 3 字符的词——无规则
	// 命中时黄标「该字段未脱敏」，不静默放行（案号区段先屏蔽防误伤）。
	reOverseasCapitalRun = regexp.MustCompile(`[A-Z][A-Za-z.'-]{2,}(?:\s[A-Z][A-Za-z.'-]{2,})+`)
	// 门牌级地址（补漏）：不含 市/区/县 前缀的「××路88号院3号楼」「××村7组」
	// 形态——reAddress 匹配不到，此前会整段漏网。保留到路/街/村级，其后全抹。
	// 第二组字符集刻意只含门牌/楼栋用字与数字，不含「路/线/和/平」等，
	// 避免把「路上行人」「村里说法」这类普通词吞掉。
	reAddressDetail = regexp.MustCompile(`([\p{Han}]{1,12}?(?:大道|路|街|道|巷|里|村|屯|寨))([0-9A-Za-z\-—（）()号楼单元室栋幢院组层弄排期甲乙丙丁东南西北]{1,30})`)
)

// overseasCityOf 区/县级 → 市级映射（G-6 泛化到市级）：最小地名表，随
// 法域需要扩充——识别不了的区不猜，退到 capital-run 黄标如实上浮。
var overseasCityOf = map[string]string{
	"布鲁克林": "纽约市", "曼哈顿": "纽约市", "皇后区": "纽约市",
	"布朗克斯": "纽约市", "史泰登岛": "纽约市", "国王县": "纽约市", "金斯县": "纽约市",
}

// IsForeignCaseNo 报告案号是否命中境外案式（现覆盖纽约式 Index/Docket
// 案卷号）——App 判定境外法域用（G-5 报错分型 / G-6 境外地址规则）。
func IsForeignCaseNo(caseNo string) bool {
	return strings.TrimSpace(caseNo) != "" && reCaseNoForeign.MatchString(caseNo)
}

// Redactor 脱敏器：names 为本方已知当事人姓名列表，做一致替换。
type Redactor struct {
	names    []string
	restore  map[string]string // token -> original
	counter  int
	overseas bool     // 境外法域地址规则已启用（G-6，EnableOverseasRules 后经案件法域判定）
	replaced []string // 本次扫描命中的姓名（审计用，按登记顺序）
}

// EnableOverseasRules 启用境外法域地址规则（G-6）：站名/站点泛化、
// 区县级地名泛化到市级、残留地名形态黄标。由 App 按当前案件法域
// （案由含「境外」或案号命中境外案式）判定后调用；未启用则行为与
// 境内完全一致，零回归。
func (r *Redactor) EnableOverseasRules() { r.overseas = true }

// New 创建脱敏器。names 中的姓名将按出现顺序替换为 PERSON_001、PERSON_002 …
func New(names []string) *Redactor {
	r := &Redactor{names: names, restore: map[string]string{}}
	for _, n := range names {
		r.counter++
		token := fmt.Sprintf("PERSON_%03d", r.counter)
		r.restore[token] = n
	}
	return r
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// RedactText 对文本执行强制脱敏。
func (r *Redactor) RedactText(text string) Result {
	res := Result{Text: text}
	now := time.Now()

	// 1. 姓名一致替换（可逆，依赖本地还原表）——G-7：按出现位置最长
	//    优先 + 词边界一次扫描完成（英文名要求两侧紧邻非 ASCII 字母，
	//    杜绝「Craig S. Walker」套嵌「Walker」错替；中文姓名无词边界
	//    概念，按子串命中），不再靠登记顺序的调用方自觉。
	res.Text = r.replaceNames(res.Text)
	for _, name := range r.replaced {
		res.Actions = append(res.Actions, Action{
			RuleID: "NAME_REPLACE", OriginalHash: hash(name),
			Strategy: "replace", Restorable: true, Timestamp: now,
		})
	}

	// 2. 身份证号掩码（不可逆）：保留前 6 后 4。
	//    必须先于信用代码——18 位纯数字身份证同样落进信用代码的字符集，
	//    先掩码可彻底排除互相误伤。
	res.Text = reIDCard.ReplaceAllStringFunc(res.Text, func(m string) string {
		res.Actions = append(res.Actions, Action{
			RuleID: "IDCARD_MASK", OriginalHash: hash(m),
			Strategy: "mask", Restorable: false, Timestamp: now,
		})
		return m[:6] + "****" + m[len(m)-4:]
	})

	// 3. 统一社会信用代码掩码（不可逆）：保留前 2 后 4。
	//    含字母才算信用代码：纯 18 位数字串（身份证残留、批量编号）一律不动。
	res.Text = reUSCC.ReplaceAllStringFunc(res.Text, func(m string) string {
		if !strings.ContainsFunc(m, func(r rune) bool { return r >= 'A' && r <= 'Z' }) {
			return m
		}
		res.Actions = append(res.Actions, Action{
			RuleID: "USCC_MASK", OriginalHash: hash(m),
			Strategy: "mask", Restorable: false, Timestamp: now,
		})
		return m[:2] + strings.Repeat("*", len(m)-6) + m[len(m)-4:]
	})

	// 4. 手机号掩码（不可逆）：保留前 3 后 4
	res.Text = rePhone.ReplaceAllStringFunc(res.Text, func(m string) string {
		res.Actions = append(res.Actions, Action{
			RuleID: "PHONE_MASK", OriginalHash: hash(m),
			Strategy: "mask", Restorable: false, Timestamp: now,
		})
		return m[:3] + "****" + m[len(m)-4:]
	})

	// 5. 银行账号掩码（不可逆）：保留前 4 后 4
	res.Text = reBankCard.ReplaceAllStringFunc(res.Text, func(m string) string {
		res.Actions = append(res.Actions, Action{
			RuleID: "BANK_MASK", OriginalHash: hash(m),
			Strategy: "mask", Restorable: false, Timestamp: now,
		})
		return m[:4] + "****" + m[len(m)-4:]
	})

	// 6. 邮箱本地部分抹除（不可逆）：保留域名
	res.Text = reEmail.ReplaceAllStringFunc(res.Text, func(m string) string {
		g := reEmail.FindStringSubmatch(m)
		res.Actions = append(res.Actions, Action{
			RuleID: "EMAIL_MASK", OriginalHash: hash(m),
			Strategy: "mask", Restorable: false, Timestamp: now,
		})
		return "***@" + g[1]
	})

	// 6.5 境外法域地址规则（G-6，EnableOverseasRules 后启用）：站名/站点
	// 泛化 → 区县级地名泛化到市级 → 残留地名形态黄标不静默放行。
	if r.overseas {
		res.Text = reOverseasStation.ReplaceAllStringFunc(res.Text, func(m string) string {
			res.Actions = append(res.Actions, Action{
				RuleID: "OVERSEAS_STATION_GENERALIZE", OriginalHash: hash(m),
				Strategy: "generalize", Restorable: false, Timestamp: now,
			})
			return "[站名已泛化]"
		})
		for district, city := range overseasCityOf {
			n := strings.Count(res.Text, district)
			if n == 0 {
				continue
			}
			res.Text = strings.ReplaceAll(res.Text, district, city)
			res.Actions = append(res.Actions, Action{
				RuleID: "OVERSEAS_DISTRICT_GENERALIZE", OriginalHash: hash(district),
				Strategy: "generalize", Restorable: false, Timestamp: now,
			})
			// 相邻同城 token 去重（「布鲁克林国王县」→ 纽约市）。
			for strings.Contains(res.Text, city+city) {
				res.Text = strings.ReplaceAll(res.Text, city+city, city)
			}
		}
		// 残留境外地名启发式：案号区段先屏蔽（防「Index No.」误伤），
		// 仍命中即黄标 action（导出报告据此黄标「该字段未脱敏」）。
		probe := reCaseNo.ReplaceAllString(res.Text, "  ")
		if reOverseasCapitalRun.MatchString(probe) {
			res.Actions = append(res.Actions, Action{
				RuleID: "ADDRESS_OVERSEAS_UNFLAGGED", OriginalHash: "",
				Strategy: "flag", Restorable: false, Timestamp: now,
			})
		}
	}

	// 7. 地址泛化（不可逆）：保留到市/区/县
	res.Text = reAddress.ReplaceAllStringFunc(res.Text, func(m string) string {
		g := reAddress.FindStringSubmatch(m)
		res.Actions = append(res.Actions, Action{
			RuleID: "ADDRESS_GENERALIZE", OriginalHash: hash(m),
			Strategy: "generalize", Restorable: false, Timestamp: now,
		})
		return g[1]
	})

	// 8. 门牌级地址（不可逆）：无 市/区/县 前缀的「××路88号院3号楼」形态，
	//    保留到路/街/村级，门牌与楼栋单元一律抹除。
	res.Text = reAddressDetail.ReplaceAllStringFunc(res.Text, func(m string) string {
		g := reAddressDetail.FindStringSubmatch(m)
		res.Actions = append(res.Actions, Action{
			RuleID: "ADDRESS_DETAIL_GENERALIZE", OriginalHash: hash(m),
			Strategy: "generalize", Restorable: false, Timestamp: now,
		})
		return g[1]
	})

	// 9. 案号保留（不脱敏），仅记录审计——G-2：多法域正则识别，识别不到
	//    不造审计（「无案号」如实缺省，与旧版 民初/民终 字面检查相比不再
	//    把普通含「民初/民终」叙述当成案式，也不漏纽约式案卷号）。
	if len(reCaseNo.FindAllString(res.Text, -1)) > 0 {
		res.Actions = append(res.Actions, Action{
			RuleID: "CASE_NO_KEEP", OriginalHash: "",
			Strategy: "keep", Restorable: false, Timestamp: now,
		})
	}

	return res
}

func (r *Redactor) tokenFor(name string) string {
	for token, orig := range r.restore {
		if orig == name {
			return token
		}
	}
	r.counter++
	token := fmt.Sprintf("PERSON_%03d", r.counter)
	r.restore[token] = name
	return token
}

// replaceNames 按出现位置一致替换（G-7）：候选按长度降序，单次扫描
// 内最长匹配优先；英文名（纯 ASCII）要求两侧紧邻字符不是 ASCII
// 字母（词边界），中文姓名按子串命中。命中姓名记入 r.replaced（按
// 登记顺序，供审计一致留痕）。
func (r *Redactor) replaceNames(text string) string {
	candidates := make([]string, 0, len(r.names))
	seen := map[string]bool{}
	for _, n := range r.names {
		if n != "" && !seen[n] {
			seen[n] = true
			candidates = append(candidates, n)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return len([]rune(candidates[i])) > len([]rune(candidates[j]))
	})
	ascii := map[string]bool{}
	for _, n := range candidates {
		isASCII := true
		for _, rr := range n {
			if rr > 127 {
				isASCII = false
				break
			}
		}
		ascii[n] = isASCII
	}
	runes := []rune(text)
	var b strings.Builder
	hitSet := map[string]bool{}
	i := 0
	for i < len(runes) {
		hit := ""
		for _, n := range candidates {
			nr := []rune(n)
			if i+len(nr) > len(runes) || !slices.Equal(runes[i:i+len(nr)], nr) {
				continue
			}
			if ascii[n] {
				// 词边界只卡 ASCII 字母紧邻——中文/空格紧邻不算越界。
				if i > 0 && isASCIILetter(runes[i-1]) {
					continue
				}
				if i+len(nr) < len(runes) && isASCIILetter(runes[i+len(nr)]) {
					continue
				}
			}
			hit = n
			break
		}
		if hit != "" {
			b.WriteString(r.tokenFor(hit))
			hitSet[hit] = true
			i += len([]rune(hit))
			continue
		}
		b.WriteRune(runes[i])
		i++
	}
	r.replaced = nil
	for _, n := range r.names {
		if hitSet[n] {
			r.replaced = append(r.replaced, n)
		}
	}
	return b.String()
}

func isASCIILetter(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
}

// RestoreTable 导出本地还原表（仅授权场景使用）。
func (r *Redactor) RestoreTable() []RestoreEntry {
	entries := make([]RestoreEntry, 0, len(r.restore))
	for token, orig := range r.restore {
		entries = append(entries, RestoreEntry{Token: token, Original: orig})
	}
	return entries
}

// Restore 按还原表还原 token。无对应条目时原样返回。
func (r *Redactor) Restore(token string) string {
	if orig, ok := r.restore[token]; ok {
		return orig
	}
	return token
}
