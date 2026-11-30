// 游戏原始表加载：datapack 模块与测试 fixture 的统一入口。
package dob

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ModuleDefaults 是 datapack 模块键 → 表名。
var ModuleDefaults = map[string]string{
	"chars":              "char.data",
	"mods":               "mod.data",
	"buffs":              "buff.data",
	"effects":            "effect.data",
	"weapons":            "weapon.data",
	"pets":               "pet.data",
	"pet_entries":        "pet.data",
	"monsters":           "monster.data",
	"traces":             "trace.data",
	"transcend_equip":    "dnaseasonequip.data",
	"transcend_progress": "dnaseasonprogress.data",
	"transcend_buff":     "transcendbuff.data",
}

// TranscendModule 是升华模块的模块 id 与 Rust 派生载荷需要的命名导出。
type TranscendModule struct {
	Module  string
	Exports []string
}

// TranscendModules 是表名 → 升华模块（整模块无 default 导出；ModuleStore 按 `模块 id:导出名` 拉取）。
var TranscendModules = map[string]TranscendModule{
	"transcend_equip":    {"dnaseasonequip", []string{"affixes", "slots", "inlays", "uniqueEquips"}},
	"transcend_progress": {"dnaseasonprogress", []string{"talents", "stages"}},
	"transcend_buff":     {"transcendbuff", []string{"TRANSCEND_BUFFS", "UNIQUE_AFFIX_MAP"}},
}

// TranscendExportKinds 是升华导出名 → gameData 拉取口径（对象型按 `{key: value}` 归一化）。
var TranscendExportKinds = map[string]string{"UNIQUE_AFFIX_MAP": "object"}

// ObjectTables 是对象型表：模块 default 导出为 `{key: [...]}`（traceEffectData）。
var ObjectTables = map[string]bool{"traces": true}

// DatasetKinds 是表名 → gameData 拉取口径（对象型表按 object 归一化）。
var DatasetKinds = map[string]string{"traces": "object"}

// 溯源根源上限与技能等级固定模式（与 TS `TRACE_LEVEL_MAX` 同口径）。
const traceLevelMax = 7

const traceSkillLevelNote = "技能等级固定模式（3 溯 战技+2/被动+1、5 溯 终结技+2/被动+1）"

var traceSkillPatterns = []struct {
	root  int
	attrs map[string]float64
}{
	{3, map[string]float64{"E技能等级": 2, "P技能等级": 1}},
	{5, map[string]float64{"Q技能等级": 2, "P技能等级": 1}},
}

// PetExports 是表名 → pet.data 内的导出名（魔灵表即 default 导出，对齐 gameData pet 数据集）。
var PetExports = map[string]string{"pets": "default", "pet_entries": "petEntrys"}

// DatasetDefaults 是表名 → gameData 数据集 id。
var DatasetDefaults = map[string]string{
	"chars":              "char",
	"mods":               "mod",
	"buffs":              "buff",
	"effects":            "effect",
	"weapons":            "weapon",
	"pets":               "pet",
	"pet_entries":        "pet:petEntrys",
	"monsters":           "monster",
	"traces":             "trace",
	"transcend_equip":    "dnaseasonequip",
	"transcend_progress": "dnaseasonprogress",
	"transcend_buff":     "transcendbuff",
}

// GameDataTables 是原始表容器：lists + 派生索引。
type GameDataTables struct {
	Raw        map[string]any
	Chars      []any
	Mods       []any
	Buffs      []any
	Effects    []any
	Weapons    []any
	Pets       []any
	PetEntries []any
	Monsters   []any
	Traces     map[string]any
	Curves     map[string]any

	TranscendEquip    map[string]any
	TranscendProgress map[string]any
	TranscendBuff     map[string]any

	traceEffects map[string]any

	CharByID       map[string]map[string]any
	CharByName     map[string]map[string]any
	ModByID        map[string]map[string]any
	BuffByName     map[string]map[string]any
	WeaponByID     map[string]map[string]any
	WeaponByName   map[string]map[string]any
	ModEffectByID  map[string]map[string]any
	WeaponEffectBy map[string]map[string]any
	PetByID        map[string]map[string]any
	MonsterByID    map[string]map[string]any
	TraitsByLevel  map[string]map[int]map[string]any
}

func tableList(raw map[string]any, table string) []any {
	out := []any{}
	for _, v := range AsList(raw[table]) {
		if v == nil {
			continue
		}
		out = append(out, v)
	}
	return out
}

func tableMap(raw map[string]any, table string) map[string]any {
	if m, ok := raw[table].(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

// NewGameDataTables 装配派生索引。
func NewGameDataTables(raw map[string]any) *GameDataTables {
	t := &GameDataTables{Raw: raw}
	t.Chars = tableList(raw, "chars")
	t.Mods = tableList(raw, "mods")
	t.Buffs = tableList(raw, "buffs")
	t.Effects = tableList(raw, "effects")
	t.Weapons = tableList(raw, "weapons")
	t.Pets = tableList(raw, "pets")
	t.PetEntries = tableList(raw, "pet_entries")
	t.Monsters = tableList(raw, "monsters")
	t.Traces = map[string]any{}
	if m, ok := raw["traces"].(map[string]any); ok {
		t.Traces = m
	}
	if c, ok := raw["curves"].(map[string]any); ok {
		t.Curves = c
	} else {
		t.Curves = map[string]any{}
	}
	t.TranscendEquip = tableMap(raw, "transcend_equip")
	t.TranscendProgress = tableMap(raw, "transcend_progress")
	t.TranscendBuff = tableMap(raw, "transcend_buff")
	t.CharByID = map[string]map[string]any{}
	t.CharByName = map[string]map[string]any{}
	for _, c := range t.Chars {
		if m, ok := c.(map[string]any); ok {
			t.CharByID[IDKey(m["id"])] = m
			if name, ok := m["名称"].(string); ok {
				t.CharByName[name] = m
			}
		}
	}
	t.ModByID = map[string]map[string]any{}
	for _, m := range t.Mods {
		if mm, ok := m.(map[string]any); ok {
			t.ModByID[IDKey(mm["id"])] = mm
		}
	}
	t.BuffByName = map[string]map[string]any{}
	for _, b := range t.Buffs {
		if mm, ok := b.(map[string]any); ok {
			if name, ok := mm["名称"].(string); ok {
				t.BuffByName[name] = mm
			}
		}
	}
	t.WeaponByID = map[string]map[string]any{}
	t.WeaponByName = map[string]map[string]any{}
	for _, w := range t.Weapons {
		if mm, ok := w.(map[string]any); ok {
			t.WeaponByID[IDKey(mm["id"])] = mm
			if name, ok := mm["名称"].(string); ok {
				t.WeaponByName[name] = mm
			}
		}
	}
	t.ModEffectByID = map[string]map[string]any{}
	t.WeaponEffectBy = map[string]map[string]any{}
	for _, e := range t.Effects {
		mm, ok := e.(map[string]any)
		if !ok || mm["id"] == nil {
			continue
		}
		if _, ok := t.ModByID[IDKey(mm["id"])]; ok {
			t.ModEffectByID[IDKey(mm["id"])] = mm
		}
		if _, ok := t.WeaponByID[IDKey(mm["id"])]; ok {
			t.WeaponEffectBy[IDKey(mm["id"])] = mm
		}
	}
	t.PetByID = map[string]map[string]any{}
	for _, p := range t.Pets {
		if mm, ok := p.(map[string]any); ok {
			t.PetByID[IDKey(mm["id"])] = mm
		}
	}
	t.MonsterByID = map[string]map[string]any{}
	for _, m := range t.Monsters {
		if mm, ok := m.(map[string]any); ok {
			t.MonsterByID[IDKey(mm["id"])] = mm
		}
	}
	t.TraitsByLevel = map[string]map[int]map[string]any{}
	for _, e := range t.PetEntries {
		mm, ok := e.(map[string]any)
		if !ok {
			continue
		}
		bid := IDKey(mm["bid"])
		level := 1
		if lv, ok := mm["level"]; ok && IsNum(lv) {
			level = int(Num(lv))
		} else if r, ok := mm["r"]; ok && IsNum(r) {
			level = int(Num(r)) - 2
		}
		inner, ok := t.TraitsByLevel[bid]
		if !ok {
			inner = map[int]map[string]any{}
			t.TraitsByLevel[bid] = inner
		}
		inner[level] = mm
	}
	return t
}

// TablesFromDict 测试/离线入口：直接接受原始表（不接受 nil 条目）。
func TablesFromDict(raw map[string]any) (*GameDataTables, error) {
	for _, table := range []string{"chars", "mods", "buffs", "effects", "weapons", "pets", "pet_entries", "monsters"} {
		for _, v := range AsList(raw[table]) {
			if v == nil {
				return nil, &DobApiError{Message: "原始表 " + table + " 含 null 条目，请先清理", Code: "null_entry"}
			}
		}
	}
	return NewGameDataTables(raw), nil
}

// TraitByLevel 潜质目录查询。
func (t *GameDataTables) TraitByLevel(bid V, level int) map[string]any {
	if inner, ok := t.TraitsByLevel[IDKey(bid)]; ok {
		return inner[level]
	}
	return nil
}

// TraceEffectsTable 返回 wasm modules 的 `traceEffects` 静态表：
// 精确条目覆盖同根源派生条目，其余由 `{角色名}{N}溯` 手写 BUFF / 固定技能等级模式补齐。
func (t *GameDataTables) TraceEffectsTable() map[string]any {
	if t.traceEffects == nil {
		t.traceEffects = buildTraceEffectTable(t)
	}
	return t.traceEffects
}

// deriveLegacyTraceAttrs 把 `{角色名}{N}溯` 手写 BUFF 的 attr 物化为 1 级属性表（对齐 LeveledBuff(buff, 1)）。
func deriveLegacyTraceAttrs(buff map[string]any) map[string]any {
	attrs := map[string]any{}
	scale := Num(buff["a"])
	if !IsNum(buff["a"]) || scale == 0 {
		scale = 1
	}
	curveB := Num(buff["b"])
	if !IsNum(buff["b"]) || curveB == 0 {
		curveB = 1
	}
	// 1 级物化：等级先按 lx / mx 钳制，数值 = attr / a × (1 + (等级 - lx) / b)
	level := 1.0
	lx := 1.0
	if IsNum(buff["lx"]) {
		lx = Num(buff["lx"])
		if lx > level {
			level = lx
		}
	}
	mx := 1.0
	if IsNum(buff["mx"]) && Num(buff["mx"]) != 0 {
		mx = Num(buff["mx"])
	}
	if mx < level {
		level = mx
	}
	factor := 1 + (level-lx)/curveB
	for prop, value := range AsMap(buff["attr"]) {
		switch v := value.(type) {
		case string:
			attrs[prop] = v
		case []any:
			nums := []any{}
			for _, item := range v {
				if IsNum(item) {
					nums = append(nums, item)
				}
			}
			attrs[prop] = nums
		default:
			// TS 用原始键查物化表；`@` 前缀键在物化表里已剥离，查不到即丢弃
			if !IsNum(value) || strings.HasPrefix(prop, "@") {
				continue
			}
			per := Num(value) / scale * factor
			if prop == "神智回复" || prop == "单次神智回复" {
				per = math.Floor(per + 0.5)
			}
			if !math.IsNaN(per) && !math.IsInf(per, 0) && per != 0 {
				attrs[prop] = per
			}
		}
	}
	return attrs
}

// traceTarget 按手写 BUFF 的 `条件.队友` 推导作用范围。
func traceTarget(buff map[string]any) string {
	switch S(AsMap(buff["条件"]), "队友") {
	case "all":
		return "all-teammates"
	case "other":
		return "other-teammates"
	default:
		return "self"
	}
}

// buildTraceEffectTable 构造静态溯源表（与 TS buildTraceEffectTable 同口径）。
func buildTraceEffectTable(tables *GameDataTables) map[string]any {
	table := map[string]any{}
	seen := map[string]bool{}
	for _, raw := range tables.Chars {
		char := AsMap(raw)
		if char == nil || !IsNum(char["id"]) {
			continue
		}
		charID := int(Num(char["id"]))
		key := IDKey(charID)
		if seen[key] {
			continue
		}
		seen[key] = true
		traces := AsList(char["溯源"])
		if len(traces) == 0 {
			continue
		}
		maxGrade := len(traces)
		if maxGrade > traceLevelMax {
			maxGrade = traceLevelMax
		}
		exactGrades := map[int]bool{}
		effects := []any{}
		for _, item := range AsList(tables.Traces[key]) {
			effect := AsMap(item)
			if effect == nil {
				continue
			}
			effects = append(effects, effect)
			exactGrades[int(Num(effect["grade"]))] = true
		}
		name := S(char, "名称")
		for grade := 1; grade <= maxGrade; grade++ {
			if exactGrades[grade] {
				continue
			}
			buff := tables.BuffByName[name+strconv.Itoa(grade)+"溯"]
			if buff == nil || IDKey(buff["id"]) != key {
				continue
			}
			attrs := deriveLegacyTraceAttrs(buff)
			if len(attrs) == 0 {
				continue
			}
			effect := map[string]any{
				"charId": charID,
				"grade":  grade,
				"name":   S(buff, "名称"),
				"target": traceTarget(buff),
				"attrs":  attrs,
			}
			if IsNum(buff["mx"]) && Num(buff["mx"]) > 1 {
				effect["mx"] = int(math.Round(Num(buff["mx"])))
			}
			effects = append(effects, effect)
		}
		for _, pattern := range traceSkillPatterns {
			if pattern.root > maxGrade || exactGrades[pattern.root] {
				continue
			}
			attrs := map[string]any{}
			for prop, value := range pattern.attrs {
				attrs[prop] = value
			}
			effects = append(effects, map[string]any{
				"charId": charID,
				"grade":  pattern.root,
				"name":   fmt.Sprintf("第%d根源", pattern.root),
				"target": "self",
				"attrs":  attrs,
				"note":   traceSkillLevelNote,
			})
		}
		if len(effects) > 0 {
			sort.SliceStable(effects, func(i, j int) bool {
				return Num(AsMap(effects[i])["grade"]) < Num(AsMap(effects[j])["grade"])
			})
			table[key] = effects
		}
	}
	return table
}

// TableSource 是原始表数据源抽象接口：两种加载通道的统一入口。
type TableSource interface {
	LoadTables() (*GameDataTables, error)
}

// ResolveTables 把 GameDataTables | TableSource 归一为 GameDataTables。
func ResolveTables(source any) (*GameDataTables, error) {
	if t, ok := source.(*GameDataTables); ok && t != nil {
		return t, nil
	}
	if loader, ok := source.(TableSource); ok && loader != nil {
		return loader.LoadTables()
	}
	return nil, &DobApiError{Message: "无法解析原始表数据源（需 GameDataTables 或实现 LoadTables()）", Code: "bad_source"}
}
