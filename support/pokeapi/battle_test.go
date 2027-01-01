package pokeapi

import (
	"slices"
	"testing"
)

// Geodude's base stats, from PokeAPI.
var geodudeBase = BaseStats{HP: 40, Attack: 80, Defense: 100, SpAttack: 30, SpDefense: 30, Speed: 20}

func TestCalcStats(t *testing.T) {
	cases := []struct {
		name   string
		base   BaseStats
		level  int
		iv     int
		nature string
		want   Stats
	}{
		// HP = (2·40+0)·12/100 + 12 + 10 = 9 + 22 = 31; Attack = (2·80+0)·12/100 + 5 = 19 + 5 = 24.
		{"geodude lv12 iv0 neutral", geodudeBase, 12, 0, "", Stats{HP: 31, Attack: 24, Defense: 29, SpAttack: 12, SpDefense: 12, Speed: 9}},
		// HP = 111·12/100 + 22 = 13 + 22 = 35; Attack = 191·12/100 + 5 = 22 + 5 = 27.
		{"geodude lv12 iv31 neutral", geodudeBase, 12, 31, "hardy", Stats{HP: 35, Attack: 27, Defense: 32, SpAttack: 15, SpDefense: 15, Speed: 13}},
		// Adamant: Attack 27·1.1 = 29.7 → 29, Sp. Atk 15·0.9 = 13.5 → 13.
		{"geodude lv12 iv31 adamant", geodudeBase, 12, 31, "adamant", Stats{HP: 35, Attack: 29, Defense: 32, SpAttack: 13, SpDefense: 15, Speed: 13}},
		// Base 100 at Lv 100 with 31 IVs: HP 341, others 236; Modest 236·1.1 = 259.6 → 259 and 236·0.9 = 212.4 → 212.
		{"base 100 lv100 modest", BaseStats{100, 100, 100, 100, 100, 100}, 100, 31, "modest", Stats{HP: 341, Attack: 212, Defense: 236, SpAttack: 259, SpDefense: 236, Speed: 236}},
		{"shedinja keeps 1 hp", BaseStats{HP: 1, Attack: 90, Defense: 45, SpAttack: 30, SpDefense: 30, Speed: 40}, 50, 31, "", Stats{HP: 1, Attack: 110, Defense: 65, SpAttack: 50, SpDefense: 50, Speed: 60}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CalcStats(tc.base, tc.level, tc.iv, tc.nature); got != tc.want {
				t.Fatalf("CalcStats = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestNaturesAreTheGames25(t *testing.T) {
	if len(Natures) != 25 {
		t.Fatalf("len(Natures) = %d, want 25", len(Natures))
	}
	neutral := 0
	for _, nature := range Natures {
		if nature.Up == "" {
			neutral++
		}
	}
	if neutral != 5 {
		t.Fatalf("neutral natures = %d, want 5", neutral)
	}
}

func TestDamage(t *testing.T) {
	// Lv 20, power 90, attack 30 into defense 25:
	// floor(2·20/5 + 2) = 10; 10·90·30 = 27000; /25 = 1080; /50 = 21; +2 = 23.
	surf := DamageInput{Level: 20, Power: 90, Attack: 30, Defense: 25, Roll: 85}

	cases := []struct {
		name string
		edit func(in *DamageInput)
		want int
	}{
		// 23·85/100 = 19.55 → 19.
		{"plain low roll", func(in *DamageInput) {}, 19},
		// 23·100/100 = 23.
		{"plain high roll", func(in *DamageInput) { in.Roll = 100 }, 23},
		// 19·1.5 = 28.5, rounded half down → 28.
		{"stab rounds half down", func(in *DamageInput) { in.STAB = true }, 28},
		// 28 · 2 = 56.
		{"stab super effective", func(in *DamageInput) { in.STAB, in.Doublings = true, 1 }, 56},
		// 19 · 4 = 76.
		{"double super effective", func(in *DamageInput) { in.Doublings = 2 }, 76},
		// 19 / 2 = 9.5 → 9.
		{"resisted", func(in *DamageInput) { in.Doublings = -1 }, 9},
		// 19 / 2 / 2 = 4.
		{"double resisted", func(in *DamageInput) { in.Doublings = -2 }, 4},
		{"immune", func(in *DamageInput) { in.Immune, in.STAB, in.Doublings = true, true, 1 }, 0},
		// Crit before the roll: 23·1.5 = 34.5 → 34; 34·85/100 = 28.9 → 28.
		{"crit low roll", func(in *DamageInput) { in.Crit = true }, 28},
		// 34 → 28 → STAB 42 → ×2 = 84.
		{"crit stab super effective", func(in *DamageInput) { in.Crit, in.STAB, in.Doublings = true, true, 1 }, 84},
		// High roll STAB: 23·1.5 = 34.5, rounded half down → 34.
		{"high roll stab", func(in *DamageInput) { in.Roll, in.STAB = 100, true }, 34},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := surf
			tc.edit(&in)
			if got := Damage(in); got != tc.want {
				t.Fatalf("Damage = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDamageIsAtLeastOne(t *testing.T) {
	// floor(2·2/5 + 2) = 2; 2·10·5 = 100; /200 = 0; /50 = 0; +2 = 2; roll → 1; ×¼ → 0, raised to 1.
	in := DamageInput{Level: 2, Power: 10, Attack: 5, Defense: 200, Doublings: -2, Roll: 85}
	if got := Damage(in); got != 1 {
		t.Fatalf("Damage = %d, want 1", got)
	}
}

// chart is a tiny Gen 6+ chart covering the fixtures' types.
var chart = TypeChart{
	"normal":   {DoubleDamageFrom: []string{"fighting"}, NoDamageFrom: []string{"ghost"}},
	"ghost":    {DoubleDamageFrom: []string{"ghost", "dark"}, HalfDamageFrom: []string{"poison", "bug"}, NoDamageFrom: []string{"normal", "fighting"}},
	"water":    {DoubleDamageFrom: []string{"electric", "grass"}, HalfDamageFrom: []string{"steel", "fire", "water", "ice"}},
	"rock":     {DoubleDamageFrom: []string{"water", "grass", "fighting", "ground", "steel"}, HalfDamageFrom: []string{"normal", "fire", "poison", "flying"}},
	"ground":   {DoubleDamageFrom: []string{"water", "grass", "ice"}, HalfDamageFrom: []string{"poison", "rock"}, NoDamageFrom: []string{"electric"}},
	"fire":     {DoubleDamageFrom: []string{"water", "ground", "rock"}, HalfDamageFrom: []string{"fire", "grass", "ice", "bug", "steel", "fairy"}},
	"dragon":   {DoubleDamageFrom: []string{"ice", "dragon", "fairy"}, HalfDamageFrom: []string{"fire", "water", "grass", "electric"}},
	"fairy":    {DoubleDamageFrom: []string{"poison", "steel"}, HalfDamageFrom: []string{"fighting", "bug", "dark"}, NoDamageFrom: []string{"dragon"}},
	"electric": {DoubleDamageFrom: []string{"ground"}, HalfDamageFrom: []string{"electric", "flying", "steel"}},
}

func TestEffectiveness(t *testing.T) {
	cases := []struct {
		move      string
		defender  []string
		doublings int
		immune    bool
	}{
		{"water", []string{"Rock", "Ground"}, 2, false},
		{"normal", []string{"Rock", "Ground"}, -1, false},
		{"electric", []string{"Rock", "Ground"}, 0, true},
		{"fire", []string{"Water"}, -1, false},
		{"dragon", []string{"Fairy"}, 0, true},
		{"fighting", []string{"Normal"}, 1, false},
	}
	for _, tc := range cases {
		doublings, immune := chart.Effectiveness(tc.move, tc.defender)
		if doublings != tc.doublings || immune != tc.immune {
			t.Errorf("Effectiveness(%s, %v) = %d, %v; want %d, %v", tc.move, tc.defender, doublings, immune, tc.doublings, tc.immune)
		}
	}
}

func TestMoveKinds(t *testing.T) {
	cases := []struct {
		move Move
		want MoveKind
	}{
		{Move{Name: "growl", DamageClass: "status", Category: "net-good-stats"}, MoveStatus},
		{Move{Name: "surf", Power: 90, DamageClass: "special", Category: "damage"}, MoveDamage},
		{Move{Name: "seismic-toss", DamageClass: "physical", Category: "damage"}, MoveFixed},
		{Move{Name: "night-shade", DamageClass: "special", Category: "damage"}, MoveFixed},
		{Move{Name: "dragon-rage", DamageClass: "special", Category: "damage"}, MoveFixed},
		{Move{Name: "sonic-boom", DamageClass: "special", Category: "damage"}, MoveFixed},
		{Move{Name: "grass-knot", DamageClass: "special", Category: "damage"}, MoveNotModeled},
		{Move{Name: "double-slap", Power: 15, MinHits: 2, DamageClass: "physical", Category: "damage"}, MoveNotModeled},
		{Move{Name: "fissure", DamageClass: "physical", Category: "ohko"}, MoveNotModeled},
	}
	for _, tc := range cases {
		if got := tc.move.Kind(); got != tc.want {
			t.Errorf("%s.Kind() = %d, want %d", tc.move.Name, got, tc.want)
		}
	}
}

func TestBestHitUsesFixedDamageAndSkipsTheRest(t *testing.T) {
	attacker := Battler{Name: "Machop", Types: []string{"Fighting"}, Level: 25, Stats: Stats{HP: 60, Attack: 40, Defense: 30, SpAttack: 20, SpDefense: 20, Speed: 20}, Moves: []Move{
		{Name: "seismic-toss", Type: "fighting", DamageClass: "physical", Category: "damage"},
		{Name: "dragon-rage", Type: "dragon", DamageClass: "special", Category: "damage"},
		{Name: "low-kick", Type: "fighting", DamageClass: "physical", Category: "damage"},
		{Name: "leer", Type: "normal", DamageClass: "status", Category: "net-good-stats"},
	}}
	normal := Battler{Name: "Rattata", Types: []string{"Normal"}, Level: 20, Stats: Stats{HP: 100, Defense: 20, SpDefense: 20}}

	hit, skipped := BestHit(attacker, normal, chart, LowRoll)
	if hit.Move != "Dragon Rage" || hit.Damage != 40 || hit.Crit != 40 || hit.Hits != 3 {
		t.Fatalf("hit = %+v, want Dragon Rage 40 (3 hits)", hit)
	}
	if !slices.Equal(skipped, []string{"Low Kick"}) {
		t.Fatalf("skipped = %v, want [Low Kick]", skipped)
	}

	// Seismic Toss deals the user's level; Dragon Rage can't touch a Fairy.
	fairy := Battler{Name: "Clefairy", Types: []string{"Fairy"}, Level: 20, Stats: Stats{HP: 50, Defense: 20, SpDefense: 20}}
	hit, _ = BestHit(attacker, fairy, chart, LowRoll)
	if hit.Move != "Seismic Toss" || hit.Damage != 25 || hit.Hits != 2 {
		t.Fatalf("hit = %+v, want Seismic Toss 25 (2 hits)", hit)
	}

	// A Ghost is immune to both: nothing modeled deals damage.
	ghost := Battler{Name: "Gastly", Types: []string{"Ghost"}, Level: 20, Stats: Stats{HP: 50, Defense: 20, SpDefense: 20}}
	attacker.Moves = attacker.Moves[:1]
	if hit, _ = BestHit(attacker, ghost, chart, LowRoll); !hit.None() {
		t.Fatalf("hit = %+v, want none", hit)
	}
}

func TestBestHitPrefersFewestHitsThenMostDamage(t *testing.T) {
	attacker := Battler{Name: "Piplup", Types: []string{"Water"}, Level: 20, Stats: Stats{HP: 50, Attack: 30, SpAttack: 30, Speed: 20}, Moves: []Move{
		{Name: "pound", Power: 40, Type: "normal", DamageClass: "physical", Category: "damage"},
		{Name: "surf", Power: 90, Type: "water", DamageClass: "special", Category: "damage"},
		{Name: "bubble-beam", Power: 65, Type: "water", DamageClass: "special", Category: "damage"},
	}}
	// Surf with STAB, super effective, low roll: 56 (TestDamage), crit 84.
	defender := Battler{Name: "Geodude", Types: []string{"Fire"}, Level: 20, Stats: Stats{HP: 100, Defense: 25, SpDefense: 25}}

	hit, _ := BestHit(attacker, defender, chart, LowRoll)
	if hit.Move != "Surf" || hit.Damage != 56 || hit.Crit != 84 || hit.Hits != 2 {
		t.Fatalf("hit = %+v, want Surf 56/84 in 2 hits", hit)
	}
}

func TestFight(t *testing.T) {
	water := Move{Name: "water-gun", Power: 40, Type: "water", DamageClass: "special", Category: "damage"}
	tackle := Move{Name: "tackle", Power: 40, Type: "normal", DamageClass: "physical", Category: "damage"}

	member := Battler{Name: "Piplup", Types: []string{"Water"}, Level: 10, Stats: Stats{HP: 30, Attack: 15, Defense: 15, SpAttack: 20, SpDefense: 15, Speed: 15}, Moves: []Move{water}}
	opponent := Battler{Name: "Ponyta", Types: []string{"Fire"}, Level: 10, Stats: Stats{HP: 30, Attack: 20, Defense: 15, SpAttack: 15, SpDefense: 15, Speed: 15}, Moves: []Move{tackle}}

	// Water Gun: floor(2·10/5+2) = 6; 6·40·20 = 4800; /15 = 320; /50 = 6; +2 = 8;
	// low roll 6.8 → 6; STAB 9; ×2 = 18 → 2 hits on 30 HP.
	// Tackle (no STAB for a Fire type): 6·40·20 = 4800; /15 = 320; /50 = 6; +2 = 8;
	// high roll 8 → 4 hits on 30 HP.
	d := Fight(0, member, opponent, chart)
	if d.Yours.Damage != 18 || d.Yours.Hits != 2 || d.Theirs.Damage != 8 || d.Theirs.Hits != 4 {
		t.Fatalf("duel = %+v", d)
	}
	if d.YouFirst {
		t.Fatal("a speed tie should go to the opponent")
	}
	if !d.Survives {
		t.Fatal("2 hits against 4 survives even moving second")
	}

	// Moving second, a tie in hits to KO loses.
	opponent.Stats.HP = 36 // 18 · 2 = 36: still 2 hits
	member.Stats.HP = 16   // 8 · 2 = 16: now 2 hits too
	if d = Fight(0, member, opponent, chart); d.Survives {
		t.Fatalf("equal hits moving second should not survive: %+v", d)
	}
	member.Stats.Speed = 16
	if d = Fight(0, member, opponent, chart); !d.Survives || !d.YouFirst {
		t.Fatalf("equal hits moving first should survive: %+v", d)
	}
}

func TestPick(t *testing.T) {
	duel := func(index int, name string, yourHits, yourDamage, theirDamage, hp int, survives bool) Duel {
		return Duel{Member: name, Index: index, MemberHP: hp, OpponentHP: 100,
			Yours: Hit{Move: "Tackle", Damage: yourDamage, Hits: yourHits}, Theirs: Hit{Move: "Bite", Damage: theirDamage, Hits: 3}, Survives: survives}
	}

	cases := []struct {
		name     string
		duels    []Duel
		want     string
		wantSafe bool
	}{
		{"a survivor beats a harder hitter that gets KO'd",
			[]Duel{duel(0, "Glass", 1, 120, 90, 50, false), duel(1, "Wall", 3, 40, 10, 100, true)}, "Wall", true},
		{"fewest hits to KO among survivors",
			[]Duel{duel(0, "Slow", 3, 40, 10, 100, true), duel(1, "Fast", 2, 55, 30, 100, true)}, "Fast", true},
		{"then least damage taken, as a share of HP",
			[]Duel{duel(0, "Frail", 2, 55, 30, 60, true), duel(1, "Bulky", 2, 55, 40, 100, true)}, "Bulky", true},
		{"then team order",
			[]Duel{duel(0, "First", 2, 55, 30, 100, true), duel(1, "Second", 2, 60, 30, 100, true)}, "First", true},
		{"nobody survives: the hardest hitter, not safe",
			[]Duel{duel(0, "Weak", 3, 40, 90, 50, false), duel(1, "Strong", 2, 70, 90, 50, false)}, "Strong", false},
		{"nobody survives, equal damage: team order",
			[]Duel{duel(0, "First", 2, 70, 90, 50, false), duel(1, "Second", 2, 70, 90, 50, false)}, "First", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pick, safe, ok := Pick(tc.duels)
			if !ok || pick.Member != tc.want || safe != tc.wantSafe {
				t.Fatalf("Pick = %s (safe %v, ok %v), want %s (safe %v)", pick.Member, safe, ok, tc.want, tc.wantSafe)
			}
		})
	}

	if _, _, ok := Pick(nil); ok {
		t.Fatal("Pick(nil) should report no pick")
	}
}

func TestReasons(t *testing.T) {
	d := Duel{MemberHP: 107, OpponentHP: 100,
		Yours:  Hit{Move: "Surf", Damage: 52, Crit: 78, Hits: 2},
		Theirs: Hit{Move: "Bite", Damage: 22, Crit: 34, Hits: 5}, YouFirst: true}
	// Theirs round up: 22/107 = 20.6% → 21%; 34/107 = 31.8% → 32%.
	want := []string{"Surf: 2HKO, 52% per hit, crit 78%", "Their best: Bite, 21%, crit 32%", "You move first"}
	if got := d.Reasons(); !slices.Equal(got, want) {
		t.Fatalf("Reasons = %q, want %q", got, want)
	}

	d = Duel{MemberHP: 50, OpponentHP: 40,
		Yours: Hit{Move: "Tackle", Damage: 40, Crit: 60, Hits: 1}, YourSkipped: []string{"Gyro Ball"}, TheirSkipped: []string{"Low Kick"}}
	want = []string{"Tackle: OHKO, 100% per hit, crit 150%", "Their best: no damaging move modeled", "They move first", "Not modeled: Gyro Ball (yours), Low Kick (theirs)"}
	if got := d.Reasons(); !slices.Equal(got, want) {
		t.Fatalf("Reasons = %q, want %q", got, want)
	}
}

func TestInferMoves(t *testing.T) {
	// Prinplup's BDSP level-up moves: Lv 1 moves carry an order, Lv 0 is the
	// evolution move, and Growl is learned twice.
	prinplup := []LearnedMove{
		{Move: "pound", Method: "level-up", Level: 1, Order: 4},
		{Move: "fury-attack", Method: "level-up", Level: 28},
		{Move: "tackle", Method: "level-up", Level: 1, Order: 2},
		{Move: "growl", Method: "level-up", Level: 1, Order: 3},
		{Move: "growl", Method: "level-up", Level: 4},
		{Move: "water-gun", Method: "level-up", Level: 8},
		{Move: "bubble-beam", Method: "level-up", Level: 19},
		{Move: "peck", Method: "level-up", Level: 15},
		{Move: "charm", Method: "level-up", Level: 11},
		{Move: "metal-claw", Method: "level-up", Level: 0},
		{Move: "metal-claw", Method: "level-up", Level: 1, Order: 1},
		{Move: "surf", Method: "machine"},
	}

	cases := []struct {
		level int
		want  []string
	}{
		{20, []string{"water-gun", "charm", "peck", "bubble-beam"}},
		// A move already known isn't learned again: Growl at Lv 4 changes nothing.
		{5, []string{"metal-claw", "tackle", "growl", "pound"}},
		{8, []string{"tackle", "growl", "pound", "water-gun"}},
		// Level ties keep PokeAPI's order.
		{1, []string{"metal-claw", "tackle", "growl", "pound"}},
	}
	for _, tc := range cases {
		if got := InferMoves(prinplup, tc.level); !slices.Equal(got, tc.want) {
			t.Errorf("InferMoves(%d) = %v, want %v", tc.level, got, tc.want)
		}
	}

	// Fewer than 4 moves known.
	if got := InferMoves(prinplup[:2], 30); !slices.Equal(got, []string{"pound", "fury-attack"}) {
		t.Errorf("InferMoves(short) = %v", got)
	}
}

func TestLearnableListsEveryMethodOnce(t *testing.T) {
	learnset := []LearnedMove{
		{Move: "tackle", Method: "level-up", Level: 1},
		{Move: "surf", Method: "machine"},
		{Move: "earthquake", Method: "level-up", Level: 34},
		{Move: "earthquake", Method: "machine"},
	}
	if got := Learnable(learnset); !slices.Equal(got, []string{"earthquake", "surf", "tackle"}) {
		t.Fatalf("Learnable = %v", got)
	}
}

func TestMoveInVersionGroupUsesPastValues(t *testing.T) {
	// Tackle: 35 before Black/White, 50 before Sun/Moon, 40 since.
	tackle := MoveData{Name: "tackle", Power: 40, Type: "normal", DamageClass: "physical", Past: []PastMoveValues{
		{VersionGroup: "sun-moon", Power: 50},
		{VersionGroup: "black-white", Power: 35},
	}}
	if got := tackle.In(BDSPVersionGroup).Power; got != 40 {
		t.Errorf("tackle in BDSP = %d, want 40", got)
	}
	if got := tackle.In("x-y").Power; got != 50 {
		t.Errorf("tackle in X/Y = %d, want 50", got)
	}
	if got := tackle.In("diamond-pearl").Power; got != 35 {
		t.Errorf("tackle in D/P = %d, want 35", got)
	}

	// A change after BDSP means BDSP had the older value.
	changed := MoveData{Name: "example", Power: 80, Type: "fairy", Past: []PastMoveValues{
		{VersionGroup: "scarlet-violet", Power: 90, Type: "normal"},
	}}
	if got := changed.In(BDSPVersionGroup); got.Power != 90 || got.Type != "normal" {
		t.Errorf("example in BDSP = %+v, want power 90, type normal", got)
	}
}

func TestDamageModeledOnlyInBDSP(t *testing.T) {
	for version, want := range map[string]bool{"brilliant-diamond": true, "shining-pearl": true, "firered": false, "sword": false, "legends-arceus": false} {
		if got := DamageModeled(version); got != want {
			t.Errorf("DamageModeled(%s) = %v, want %v", version, got, want)
		}
	}
}
