// 裸 `transcend` 配置（线上存储形态）parity。
//
// SDK 不一定能拿到 TS 预派生好的 `transcendEffects`：线上存储的是紧凑 `transcend`。
// Rust 核心必须用随包数据模块原生派生载荷，否则带升华装备的构筑会静默少算（分叉）。
// 夹具与 `crates/dob-calc-core/tests/parity_transcend_raw.rs` 同源（tests/golden/）。
package dob

import (
	"encoding/json"
	"testing"
)

func rawTranscendTables(t *testing.T) (*GameDataTables, map[string]any) {
	t.Helper()
	modules := loadGolden(t, "transcend_raw_data.json").(map[string]any)
	tables := NewGameDataTables(map[string]any{
		"chars":              modules["char.data"],
		"mods":               modules["mod.data"],
		"buffs":              modules["buff.data"],
		"effects":            modules["effect.data"],
		"weapons":            modules["weapon.data"],
		"pets":               modules["pet.data"],
		"pet_entries":        modules["petTraits"],
		"monsters":           modules["monster.data"],
		"transcend_equip":    modules["dnaseasonequip.data"],
		"transcend_progress": modules["dnaseasonprogress.data"],
		"transcend_buff":     modules["transcendbuff.data"],
	})
	return tables, loadGolden(t, "transcend_raw_case.json").(map[string]any)
}

func TestWasmRequestCarriesTranscendModules(t *testing.T) {
	tables, _ := rawTranscendTables(t)
	blob, err := tablesToModulesJSON(tables)
	if err != nil {
		t.Fatal(err)
	}
	var modules map[string]any
	if err := json.Unmarshal(blob, &modules); err != nil {
		t.Fatal(err)
	}
	equip := AsMap(modules["dnaseasonequip.data"])
	if len(AsList(equip["affixes"])) == 0 || len(AsList(equip["slots"])) == 0 {
		t.Errorf("升华装备模块未进入 wasm 请求: %v", AsMap(modules["dnaseasonequip.data"]))
	}
	if len(AsList(AsMap(modules["dnaseasonprogress.data"])["talents"])) == 0 {
		t.Errorf("升华天赋模块未进入 wasm 请求")
	}
	if len(AsMap(AsMap(modules["transcendbuff.data"])["UNIQUE_AFFIX_MAP"])) == 0 {
		t.Errorf("升华手写词条模块未进入 wasm 请求")
	}
}

func TestWasmRawTranscendParity(t *testing.T) {
	tables, fixture := rawTranscendTables(t)
	for _, item := range AsList(fixture["cases"]) {
		c := AsMap(item)
		name := S(c, "name")
		settings := AsMap(c["settings"])
		state, err := BuildState(int(Num(c["charId"])), settings, tables, BuildOptions{})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		engine := NewEngine(state, tables)
		expected := AsMap(c["expected"])
		if got := engine.Calculate(""); !isClose(got, Num(expected["target"])) {
			t.Errorf("%s target: wasm=%v ts=%v", name, got, Num(expected["target"]))
		}
		attrs := engine.CalculateWeaponAttributes()
		for key, want := range AsMap(expected["attributes"]) {
			if key == "weapon" || !IsNum(want) {
				continue
			}
			if got := attrs[key]; !IsNum(got) || !isClose(Num(got), Num(want)) {
				t.Errorf("%s attrs.%s: wasm=%v ts=%v", name, key, got, Num(want))
			}
		}
	}
}
