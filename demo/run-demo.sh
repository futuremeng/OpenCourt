#!/usr/bin/env bash
# 梁杰财案（liang-2026-brooklyn）三件套完整案例演示 · 可复跑脚本
#
# 配套文档：demo/liang-jiecai-2026.md
# 用法：bash demo/run-demo.sh
# 依赖：go、sqlite3、python3；其余三仓以绝对路径只读接入：
#   /Users/futuremeng/github/futuremeng/{LocalCasesData,OpenCourtData,OpenLawData}
#   （可用环境变量 GITHUB_ROOT 覆盖父目录）
#
# 全程确定性、无需模型；任何一步 FAIL 即演示不成立。
set -euo pipefail
REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GITHUB_ROOT="${GITHUB_ROOT:-/Users/futuremeng/github/futuremeng}"
LOCALCASES="$GITHUB_ROOT/LocalCasesData"
OPENCTDATA="$GITHUB_ROOT/OpenCourtData/cases/liang-2026-brooklyn"
OPENLAWDB="$GITHUB_ROOT/OpenLawData/db/openlaw.db"

step() { printf '\n======== %s ========\n' "$1"; }

# ---------- ① 语料侧：LocalCasesData 第四套语料（只读） ----------
step "① 语料侧 LocalCasesData（输入：媒体多源报道 6 篇）"
test -f "$LOCALCASES/data/liang-jiecai-incident/cases.jsonl" || {
  echo "缺语料仓：$LOCALCASES"; exit 1; }
echo "发布记录（门禁全清）: $(wc -l < "$LOCALCASES/data/liang-jiecai-incident/cases.jsonl") 条"
echo "本地扣留全集: $(wc -l < "$LOCALCASES/local_data/liang-jiecai-incident/cases.jsonl") 条"
python3 - "$LOCALCASES/data/liang-jiecai-incident/cases.jsonl" <<'PY'
import json, sys, collections
c = collections.Counter(); conf = []
for line in open(sys.argv[1]):
    r = json.loads(line)
    for v in r.get("fact_states", {}).values():
        c[v] += 1
    if r.get("claims"):
        conf.append(r.get("record_id", "?"))
print("五态分布（跨记录累计）:", dict(c.most_common()))
print("带 claims 的冲突记录:", ", ".join(conf))
PY

# ---------- ② 推演引擎：OpenCourt 台账驱动测试（本仓） ----------
step "② 推演引擎：首跑台账 14 条（tests/fixtures/liang-2026/facts.json）"
cd "$REPO"
go test -run 'TestLiangJiecai$|TestLiangJiecaiFiveStates|TestLiangJiecaiGates|TestLiangJiecaiSimulation|TestLiangJiecaiCaseSpecifics|TestLiangJiecaiConflictResolution' -count=1 -v . 2>&1 \
  | grep -E '^(=== RUN|--- PASS|--- FAIL|PASS|FAIL|ok)'
step "② 推演引擎：增量台账 12 条（demo/facts-2026-12-28.json）+ 门禁对抗集"
go test -run 'TestLiangIncremental' -count=1 -v . 2>&1 \
  | grep -E '^(=== RUN|--- PASS|--- FAIL|PASS|FAIL|ok)'
go test -run 'TestGateAdversarialCleanSweep' -count=1 -v ./eval/ 2>&1 \
  | grep -E '^(--- PASS|--- FAIL|ok|FAIL)'
echo "对抗集规模: $(grep -c . eval/samples/gate_adversarial.jsonl) 条（必拦 $(python3 -c "
import json,sys
print(sum(1 for l in open('eval/samples/gate_adversarial.jsonl') if l.strip() and json.loads(l)['expect']=='block'))") / 必放 $(python3 -c "
import json
print(sum(1 for l in open('eval/samples/gate_adversarial.jsonl') if l.strip() and json.loads(l)['expect']=='pass'))")）"

step "② 推演引擎：全量回归 go test -count=1 ./..."
_regression="$(go test -count=1 ./... 2>&1)"
echo "回归包数: $(printf '%s\n' "$_regression" | grep -cE '^(ok|FAIL|\?)')（含 4 个无测试文件包），其中通过 $(printf '%s\n' "$_regression" | grep -cE '^ok')"
printf '%s\n' "$_regression" | grep -E '^FAIL' || echo "失败包: 无"

# ---------- ③ 数据仓：OpenCourtData 归档对照（只读） ----------
step "③ 数据仓 OpenCourtData/cases/liang-2026-brooklyn/（出入以本仓为准回改）"
test -f "$OPENCTDATA/facts.jsonl" || { echo "缺数据仓：$OPENCTDATA"; exit 1; }
echo "归档事实台账: $(wc -l < "$OPENCTDATA/facts.jsonl") 行（首行五态汇总 + 14 条事实）"
head -1 "$OPENCTDATA/facts.jsonl"
ls "$OPENCTDATA"

# ---------- ④ 法条侧：OpenLawData 纽约州法检索（预期：境外纵向缺口） ----------
step "④ 法条侧 OpenLawData 检索纽约州法/未成年刑法/gang assault"
test -f "$OPENLAWDB" || { echo "缺数据仓：$OPENLAWDB"; exit 1; }
echo "法条总数: $(sqlite3 "$OPENLAWDB" 'select count(*) from law;')"
echo "Q1 按名称含「纽约」: $(sqlite3 "$OPENLAWDB" "select count(*) from law where name like '%纽约%';")"
echo "Q2 按名称含「未成年」: $(sqlite3 "$OPENLAWDB" "select count(*) from law where name like '%未成年%';")（全部为中文法域法，如未成年人保护法）"
echo "Q3 美国法域构成（州法 vs 联邦）:"
sqlite3 "$OPENLAWDB" "select '  '||effect_level||' × '||count(*) from law where jurisdiction='US' group by effect_level;"
echo "Q4 全文检索 Penal Law（命中归属核验，前 5 部）:"
sqlite3 "$OPENLAWDB" "select '  '||count(*)||' 篇 · '||substr(l.name,1,60) from article_fts f
  join article a on a.article_id=f.article_id
  join law_version v on v.version_id=a.version_id
  join law l on l.law_id=v.law_id
  where article_fts match 'Penal Law' group by l.law_id order by count(*) desc limit 5;"
echo "Q5 引擎侧 fail-closed（境外法域分型报错，见 TestLiangJiecaiCaseSpecifics）:"
grep -A2 "SearchLaw" "$REPO"/neutral/lawassist.go | head -4

printf '\n======== 演示结束：全链路可复跑 ========\n'