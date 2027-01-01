package pokeapi

import (
	"fmt"
	"slices"
	"strings"
)

// Battle Companion's damage rules for Brilliant Diamond and Shining Pearl
// (spec 10, decisions 9–14). Everything here is pure, so the unit tests pin
// it against hand-checked fixtures.

// BaseStats are a Pokemon's base stats from PokeAPI.
type BaseStats struct {
	HP, Attack, Defense, SpAttack, SpDefense, Speed int
}

// Stats are a Pokemon's actual stats at a level.
type Stats struct {
	HP, Attack, Defense, SpAttack, SpDefense, Speed int
}

// Nature raises one stat by 10% and lowers another by 10%; the five neutral
// natures name no stats.
type Nature struct {
	Name string
	Up   string
	Down string
}

// Natures lists the 25 natures in the games' order.
var Natures = []Nature{
	{"hardy", "", ""}, {"lonely", "attack", "defense"}, {"brave", "attack", "speed"},
	{"adamant", "attack", "special-attack"}, {"naughty", "attack", "special-defense"},
	{"bold", "defense", "attack"}, {"docile", "", ""}, {"relaxed", "defense", "speed"},
	{"impish", "defense", "special-attack"}, {"lax", "defense", "special-defense"},
	{"timid", "speed", "attack"}, {"hasty", "speed", "defense"}, {"serious", "", ""},
	{"jolly", "speed", "special-attack"}, {"naive", "speed", "special-defense"},
	{"modest", "special-attack", "attack"}, {"mild", "special-attack", "defense"},
	{"quiet", "special-attack", "speed"}, {"bashful", "", ""}, {"rash", "special-attack", "special-defense"},
	{"calm", "special-defense", "attack"}, {"gentle", "special-defense", "defense"},
	{"sassy", "special-defense", "speed"}, {"careful", "special-defense", "special-attack"}, {"quirky", "", ""},
}

// NatureNames returns every nature slug, for validation.
func NatureNames() []string {
	names := make([]string, 0, len(Natures))
	for _, nature := range Natures {
		names = append(names, nature.Name)
	}

	return names
}

func findNature(name string) Nature {
	for _, nature := range Natures {
		if nature.Name == name {
			return nature
		}
	}

	return Nature{}
}

// CalcStats applies the standard stat formula with 0 EVs and the same IV in
// every stat (spec 10, decision 10). An unknown or empty nature is neutral.
func CalcStats(base BaseStats, level, iv int, nature string) Stats {
	n := findNature(nature)
	other := func(stat string, value int) int {
		raw := (2*value+iv)*level/100 + 5
		switch stat {
		case n.Up:
			return raw * 110 / 100
		case n.Down:
			return raw * 90 / 100
		}

		return raw
	}

	hp := (2*base.HP+iv)*level/100 + level + 10
	if base.HP == 1 {
		hp = 1 // Shedinja
	}

	return Stats{
		HP:        hp,
		Attack:    other("attack", base.Attack),
		Defense:   other("defense", base.Defense),
		SpAttack:  other("special-attack", base.SpAttack),
		SpDefense: other("special-defense", base.SpDefense),
		Speed:     other("speed", base.Speed),
	}
}

// TypeChart holds each defending type's raw damage relations, keyed by the
// lowercase type name. PokeAPI serves the Gen 6+ chart, Fairy included.
type TypeChart map[string]DamageRelations

// Effectiveness returns how a move type hits the defender's types: the number
// of doublings (negative for halvings), or immune.
func (chart TypeChart) Effectiveness(moveType string, defender []string) (doublings int, immune bool) {
	for _, defending := range TypeNames(defender) {
		relations := chart[defending]
		switch {
		case containsFold(relations.NoDamageFrom, moveType):
			immune = true
		case containsFold(relations.DoubleDamageFrom, moveType):
			doublings++
		case containsFold(relations.HalfDamageFrom, moveType):
			doublings--
		}
	}

	return doublings, immune
}

func containsFold(names []string, name string) bool {
	return slices.ContainsFunc(names, func(candidate string) bool {
		return strings.EqualFold(candidate, name)
	})
}

// DamageInput is one hit for the damage formula.
type DamageInput struct {
	Level     int
	Power     int
	Attack    int
	Defense   int
	STAB      bool
	Doublings int
	Immune    bool
	Crit      bool
	Roll      int // the random roll, 85 to 100
}

// Damage follows the games' integer steps (spec 10, detail 22): the base
// damage floored at each stage, then the critical hit (×1.5, floored), the
// random roll (floored), STAB (×1.5, rounded half down) and type
// effectiveness (each doubling exact, each halving floored). A hit that
// isn't immune always deals at least 1.
func Damage(in DamageInput) int {
	if in.Immune {
		return 0
	}

	damage := (2*in.Level/5+2)*in.Power*in.Attack/in.Defense/50 + 2
	if in.Crit {
		damage = damage * 3 / 2
	}
	damage = damage * in.Roll / 100
	if in.STAB {
		damage = (damage*6144 + 2047) / 4096
	}
	for i := 0; i < in.Doublings; i++ {
		damage *= 2
	}
	for i := 0; i > in.Doublings; i-- {
		damage /= 2
	}
	if damage < 1 {
		damage = 1
	}

	return damage
}

// fixedDamage maps each fixed-damage move to its damage; 0 means the user's
// level (spec 10, decision 12).
var fixedDamage = map[string]int{
	"seismic-toss": 0,
	"night-shade":  0,
	"dragon-rage":  40,
	"sonic-boom":   20,
}

// MoveKind says how the damage calculation treats a move.
type MoveKind int

const (
	// MoveStatus deals no damage and is ignored.
	MoveStatus MoveKind = iota
	// MoveDamage goes through the damage formula.
	MoveDamage
	// MoveFixed deals exact damage.
	MoveFixed
	// MoveNotModeled is a variable-power, multi-hit or one-hit-KO move.
	MoveNotModeled
)

// Kind classifies a move (spec 10, decision 12).
func (m Move) Kind() MoveKind {
	switch {
	case m.DamageClass == "status":
		return MoveStatus
	case hasFixedDamage(m.Name):
		return MoveFixed
	case m.Category == "ohko", m.MinHits > 0, m.Power <= 0:
		return MoveNotModeled
	}

	return MoveDamage
}

func hasFixedDamage(name string) bool {
	_, ok := fixedDamage[name]

	return ok
}

// Battler is one side of a matchup, with its stats already worked out.
type Battler struct {
	Name  string
	Types []string
	Level int
	Stats Stats
	Moves []Move
}

// Hit is a battler's best move against a defender.
type Hit struct {
	Move   string
	Damage int // the conservative roll
	Crit   int // the conservative roll, as a critical hit
	// Hits is how many of these hits KO the defender; 0 when the move deals
	// no damage or no move is modeled.
	Hits int
}

// None reports that the battler has no damaging move it can use.
func (h Hit) None() bool {
	return h.Hits == 0
}

// BestHit returns the attacker's best move against the defender: fewest hits
// to KO, then most damage (spec 10, decision 13). It also returns the moves it
// had to skip as not modeled, by display name.
func BestHit(attacker, defender Battler, chart TypeChart, roll int) (Hit, []string) {
	var best Hit
	var skipped []string

	for _, move := range attacker.Moves {
		var damage, crit int
		switch move.Kind() {
		case MoveStatus:
			continue
		case MoveNotModeled:
			skipped = append(skipped, TitleSlug(move.Name))
			continue
		case MoveFixed:
			if _, immune := chart.Effectiveness(move.Type, defender.Types); !immune {
				damage = fixedDamage[move.Name]
				if damage == 0 {
					damage = attacker.Level
				}
				crit = damage
			}
		case MoveDamage:
			attack, defense := attacker.Stats.Attack, defender.Stats.Defense
			if move.DamageClass == "special" {
				attack, defense = attacker.Stats.SpAttack, defender.Stats.SpDefense
			}
			doublings, immune := chart.Effectiveness(move.Type, defender.Types)
			in := DamageInput{
				Level:     attacker.Level,
				Power:     move.Power,
				Attack:    attack,
				Defense:   defense,
				STAB:      containsFold(attacker.Types, move.Type),
				Doublings: doublings,
				Immune:    immune,
				Roll:      roll,
			}
			damage = Damage(in)
			in.Crit = true
			crit = Damage(in)
		}
		if damage == 0 {
			continue
		}

		hit := Hit{Move: TitleSlug(move.Name), Damage: damage, Crit: crit, Hits: hitsToKO(defender.Stats.HP, damage)}
		if best.None() || hit.Hits < best.Hits || (hit.Hits == best.Hits && hit.Damage > best.Damage) {
			best = hit
		}
	}

	return best, skipped
}

func hitsToKO(hp, damage int) int {
	return (hp + damage - 1) / damage
}

// Conservative rolls (spec 10, decision 11): your hits use the low roll and
// theirs the high roll.
const (
	LowRoll  = 85
	HighRoll = 100
)

// Conservative IVs (spec 10, decision 11): your Pokemon at 0, the opponent's
// at 31, for attacking, defending and speed alike.
const (
	YourIV     = 0
	OpponentIV = 31
)

// Duel is one team member against one opponent.
type Duel struct {
	Member       string
	Index        int // team order, for ties
	MemberHP     int
	OpponentHP   int
	Yours        Hit
	Theirs       Hit
	YouFirst     bool
	Survives     bool
	YourSkipped  []string
	TheirSkipped []string
}

// Fight works out one member against one opponent at the conservative end
// (spec 10, decisions 11 and 13).
func Fight(index int, member, opponent Battler, chart TypeChart) Duel {
	yours, yourSkipped := BestHit(member, opponent, chart, LowRoll)
	theirs, theirSkipped := BestHit(opponent, member, chart, HighRoll)

	m := Duel{
		Member:       member.Name,
		Index:        index,
		MemberHP:     member.Stats.HP,
		OpponentHP:   opponent.Stats.HP,
		Yours:        yours,
		Theirs:       theirs,
		YouFirst:     member.Stats.Speed > opponent.Stats.Speed, // a speed tie goes to the opponent
		YourSkipped:  yourSkipped,
		TheirSkipped: theirSkipped,
	}
	switch {
	case yours.None():
		m.Survives = false
	case theirs.None():
		m.Survives = true
	case m.YouFirst:
		m.Survives = yours.Hits <= theirs.Hits
	default:
		m.Survives = yours.Hits < theirs.Hits
	}

	return m
}

// Pick chooses the member to send in (spec 10, decision 13). Among members
// that KO first: fewest hits to KO, then least damage taken, then team order.
// If none does, the one that deals the most damage, and safe is false.
func Pick(matchups []Duel) (pick Duel, safe bool, ok bool) {
	if len(matchups) == 0 {
		return Duel{}, false, false
	}

	var survivors []Duel
	for _, m := range matchups {
		if m.Survives {
			survivors = append(survivors, m)
		}
	}

	if len(survivors) > 0 {
		pick = survivors[0]
		for _, m := range survivors[1:] {
			if survivorBetter(m, pick) {
				pick = m
			}
		}

		return pick, true, true
	}

	pick = matchups[0]
	for _, m := range matchups[1:] {
		if m.Yours.Damage > pick.Yours.Damage || (m.Yours.Damage == pick.Yours.Damage && m.Index < pick.Index) {
			pick = m
		}
	}

	return pick, false, true
}

func survivorBetter(a, b Duel) bool {
	if a.Yours.Hits != b.Yours.Hits {
		return a.Yours.Hits < b.Yours.Hits
	}
	// Damage taken as a share of each member's HP: a.Theirs/a.HP vs b.Theirs/b.HP.
	if taken, other := a.Theirs.Damage*b.MemberHP, b.Theirs.Damage*a.MemberHP; taken != other {
		return taken < other
	}

	return a.Index < b.Index
}

// Reasons are the pick's reason bullets (spec 14, decision 20, amending spec
// 10 decision 14), such as "Surf: 2HKO, 52% per hit, crit 78%", "Their best:
// Bite, 21%, crit 32%" and "You move first". Your percentages round down and
// theirs round up, so both stay at the conservative end.
func (m Duel) Reasons() []string {
	var reasons []string

	if m.Yours.None() {
		reasons = append(reasons, "No damaging move modeled")
	} else {
		reasons = append(reasons, fmt.Sprintf("%s: %s, %d%% per hit, crit %d%%",
			m.Yours.Move, koLabel(m.Yours.Hits),
			percentDown(m.Yours.Damage, m.OpponentHP), percentDown(m.Yours.Crit, m.OpponentHP)))
	}

	if m.Theirs.None() {
		reasons = append(reasons, "Their best: no damaging move modeled")
	} else {
		reasons = append(reasons, fmt.Sprintf("Their best: %s, %d%%, crit %d%%",
			m.Theirs.Move, percentUp(m.Theirs.Damage, m.MemberHP), percentUp(m.Theirs.Crit, m.MemberHP)))
	}

	if m.YouFirst {
		reasons = append(reasons, "You move first")
	} else {
		reasons = append(reasons, "They move first")
	}

	var skipped []string
	for _, move := range m.YourSkipped {
		skipped = append(skipped, move+" (yours)")
	}
	for _, move := range m.TheirSkipped {
		skipped = append(skipped, move+" (theirs)")
	}
	if len(skipped) > 0 {
		reasons = append(reasons, "Not modeled: "+strings.Join(skipped, ", "))
	}

	return reasons
}

func koLabel(hits int) string {
	if hits == 1 {
		return "OHKO"
	}

	return fmt.Sprintf("%dHKO", hits)
}

func percentDown(damage, hp int) int {
	return damage * 100 / hp
}

func percentUp(damage, hp int) int {
	return (damage*100 + hp - 1) / hp
}
