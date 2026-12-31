// Package prep holds game prep's checked-in story battles (spec 12). Each
// game's data is a copy of nuzlocke.data's league and routes files, embedded
// in the binary and parsed once at startup. A parse error fails startup and
// the tests, never a request (spec 12, detail 17).
package prep

import (
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
)

// Kind is a battle's kind, which picks its badge.
type Kind string

const (
	KindGym       Kind = "gym"
	KindEliteFour Kind = "elite-four"
	KindChampion  Kind = "champion"
	KindRival     Kind = "rival"
	KindVillain   Kind = "villain"
)

// Starter is one of the player's starter choices (spec 12, decision 9).
type Starter struct {
	// Slug is the starter's Pokémon slug, used in the query string.
	Slug  string
	Label string
	// Type is the starter's type, which the data's starter column names.
	Type string
}

// Member is one Pokémon on a trainer's roster. Ability and item are parsed
// but not shown (spec 12, decision 10).
type Member struct {
	Pokemon string
	Level   int
	Moves   []string
	Ability string
	Item    string
	// Starter is the player's starter type this row appears for, or ""
	// when it always appears.
	Starter string
}

// Battle is one story battle.
type Battle struct {
	// ID is the upstream id (`1`, `e1`, `b2`); it stays in the files only.
	ID   string
	Slug string
	Name string
	Kind Kind
	// Gym is the gym number, 1–8, or 0 for other battles.
	Gym      int
	Location string
	Double   bool
	Roster   []Member
}

// Game is one game's battles in story order.
type Game struct {
	Key      string
	Battles  []Battle
	Starters []Starter
}

// Catalog holds every game with prep data.
type Catalog struct {
	games    map[string]*Game
	versions map[string]string
}

// gameSpec names a game's data folder, its versions and starters.
type gameSpec struct {
	key      string
	versions []string
	starters []Starter
}

// builtinGames lists the games with prep data. One spec per game
// (spec 12, decision 15).
var builtinGames = []gameSpec{
	{
		key:      "bdsp",
		versions: []string{"brilliant-diamond", "shining-pearl"},
		starters: []Starter{
			{Slug: "turtwig", Label: "Turtwig", Type: "grass"},
			{Slug: "chimchar", Label: "Chimchar", Type: "fire"},
			{Slug: "piplup", Label: "Piplup", Type: "water"},
		},
	},
}

// Load parses every built-in game from fsys, which holds one folder per
// game with league.txt and routes.txt.
func Load(fsys fs.FS) (*Catalog, error) {
	catalog := &Catalog{games: map[string]*Game{}, versions: map[string]string{}}
	for _, spec := range builtinGames {
		league, err := fs.ReadFile(fsys, path.Join(spec.key, "league.txt"))
		if err != nil {
			return nil, err
		}
		routes, err := fs.ReadFile(fsys, path.Join(spec.key, "routes.txt"))
		if err != nil {
			return nil, err
		}
		battles, err := Parse(string(league), string(routes))
		if err != nil {
			return nil, fmt.Errorf("prep %s: %w", spec.key, err)
		}
		catalog.games[spec.key] = &Game{Key: spec.key, Battles: battles, Starters: spec.starters}
		for _, version := range spec.versions {
			catalog.versions[version] = spec.key
		}
	}

	return catalog, nil
}

// MustLoad is Load that panics, for parsing at startup.
func MustLoad(fsys fs.FS) *Catalog {
	catalog, err := Load(fsys)
	if err != nil {
		panic(err)
	}

	return catalog
}

// ForVersion returns the game with prep data for a game version.
func (c *Catalog) ForVersion(version string) (*Game, bool) {
	key, ok := c.versions[version]
	if !ok {
		return nil, false
	}

	return c.games[key], true
}

// Find returns the battle with the given slug and its position in story
// order.
func (g *Game) Find(slug string) (Battle, int, bool) {
	for i, battle := range g.Battles {
		if battle.Slug == slug {
			return battle, i, true
		}
	}

	return Battle{}, -1, false
}

// Starter returns the starter with the given slug. An unknown slug is no
// starter (spec 12, detail 20).
func (g *Game) Starter(slug string) (Starter, bool) {
	for _, starter := range g.Starters {
		if starter.Slug == slug {
			return starter, true
		}
	}

	return Starter{}, false
}

// Team returns the roster the player faces with the given starter type.
// With no starter, the starter-dependent rows are left out (spec 12,
// detail 21).
func (b Battle) Team(starterType string) []Member {
	var team []Member
	for _, member := range b.Roster {
		if member.Starter == "" || (starterType != "" && member.Starter == starterType) {
			team = append(team, member)
		}
	}

	return team
}

// HasStarterRows reports whether the roster depends on the starter.
func (b Battle) HasStarterRows() bool {
	for _, member := range b.Roster {
		if member.Starter != "" {
			return true
		}
	}

	return false
}

// LevelTarget is the highest level the player faces (spec 12, decision 11).
// With no starter, it is the highest level among all variants (detail 21).
func (b Battle) LevelTarget(starterType string) int {
	roster := b.Roster
	if starterType != "" {
		roster = b.Team(starterType)
	}
	target := 0
	for _, member := range roster {
		target = max(target, member.Level)
	}

	return target
}

// Badge is the battle's kind badge text (spec 12, detail 22).
func (b Battle) Badge() string {
	switch b.Kind {
	case KindGym:
		return "Gym " + strconv.Itoa(b.Gym)
	case KindRival:
		return "Rival"
	case KindVillain:
		return "Team Galactic"
	case KindEliteFour:
		return "Elite Four"
	case KindChampion:
		return "Champion"
	}

	return ""
}

// leagueBattle is a battle as the league file has it.
type leagueBattle struct {
	id     string
	name   string
	double bool
	roster []Member
}

// routeBattle is a battle line from the routes file.
type routeBattle struct {
	location string
	id       string
	kind     string
	name     string
}

// Parse reads a league file and a routes file into battles in story order.
func Parse(league, routes string) ([]Battle, error) {
	rosters, err := parseLeague(league)
	if err != nil {
		return nil, err
	}
	order, err := parseRoutes(routes)
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	battles := make([]Battle, 0, len(order))
	for _, line := range order {
		if seen[line.id] {
			return nil, fmt.Errorf("routes: battle %q appears more than once", line.id)
		}
		seen[line.id] = true
		roster, ok := rosters[line.id]
		if !ok {
			return nil, fmt.Errorf("routes: battle %q is not in the league file", line.id)
		}
		if roster.name != line.name {
			return nil, fmt.Errorf("battle %q: league name %q, routes name %q", line.id, roster.name, line.name)
		}
		battle := Battle{
			ID:       line.id,
			Name:     line.name,
			Location: line.location,
			Double:   roster.double,
			Roster:   roster.roster,
		}
		switch line.kind {
		case "gym-leader":
			battle.Kind = KindGym
			battle.Gym, err = strconv.Atoi(line.id)
			if err != nil || battle.Gym < 1 || battle.Gym > 8 {
				return nil, fmt.Errorf("battle %q: a gym id must be 1–8", line.id)
			}
		case "rival":
			battle.Kind = KindRival
		case "evil-team":
			battle.Kind = KindVillain
		case "elite-four":
			// The routes file lists the Champion with the Elite Four; its id
			// is "c".
			battle.Kind = KindEliteFour
			if line.id == "c" {
				battle.Kind = KindChampion
			}
		default:
			return nil, fmt.Errorf("battle %q: unknown type %q", line.id, line.kind)
		}
		battles = append(battles, battle)
	}
	for id := range rosters {
		if !seen[id] {
			return nil, fmt.Errorf("league: battle %q is not in the routes file", id)
		}
	}

	assignSlugs(battles)

	return battles, nil
}

func parseLeague(text string) (map[string]leagueBattle, error) {
	battles := map[string]leagueBattle{}
	var current *leagueBattle
	finish := func() error {
		if current == nil {
			return nil
		}
		if len(current.roster) == 0 {
			return fmt.Errorf("league: battle %q has no Pokémon", current.id)
		}
		battles[current.id] = *current

		return nil
	}

	for n, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "" || strings.HasPrefix(trimmed, "#"):
			continue
		case strings.HasPrefix(trimmed, "--"):
			if err := finish(); err != nil {
				return nil, err
			}
			fields := strings.Split(strings.TrimPrefix(trimmed, "--"), "|")
			if len(fields) < 2 || strings.TrimSpace(fields[0]) == "" || strings.TrimSpace(fields[1]) == "" {
				return nil, fmt.Errorf("league line %d: a battle needs an id and a name", n+1)
			}
			id := strings.TrimSpace(fields[0])
			if _, dup := battles[id]; dup {
				return nil, fmt.Errorf("league line %d: battle %q appears more than once", n+1, id)
			}
			current = &leagueBattle{id: id, name: strings.TrimSpace(fields[1])}
		case strings.HasPrefix(trimmed, "=="):
			if current == nil || len(current.roster) > 0 {
				return nil, fmt.Errorf("league line %d: a flag line must follow a battle header", n+1)
			}
			for _, flag := range strings.Split(strings.TrimPrefix(trimmed, "=="), "|") {
				key, value, _ := strings.Cut(flag, ":")
				if strings.TrimSpace(key) == "double" {
					current.double = strings.TrimSpace(value) == "true"
				}
			}
		default:
			if current == nil {
				return nil, fmt.Errorf("league line %d: a Pokémon row must follow a battle header", n+1)
			}
			member, err := parseMember(trimmed)
			if err != nil {
				return nil, fmt.Errorf("league line %d: %w", n+1, err)
			}
			current.roster = append(current.roster, member)
		}
	}
	if err := finish(); err != nil {
		return nil, err
	}

	return battles, nil
}

func parseMember(line string) (Member, error) {
	fields := strings.Split(line, "|")
	if len(fields) < 3 || len(fields) > 6 {
		return Member{}, fmt.Errorf("a row needs 3 to 6 fields, got %d", len(fields))
	}
	for len(fields) < 6 {
		fields = append(fields, "")
	}
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}

	member := Member{Pokemon: fields[0], Ability: fields[3], Item: fields[4], Starter: fields[5]}
	if member.Pokemon == "" {
		return Member{}, fmt.Errorf("a row needs a Pokémon")
	}
	level, err := strconv.Atoi(fields[1])
	if err != nil || level < 1 || level > 100 {
		return Member{}, fmt.Errorf("%s: level %q must be 1–100", member.Pokemon, fields[1])
	}
	member.Level = level
	for _, move := range strings.Split(fields[2], ",") {
		if move = strings.TrimSpace(move); move != "" {
			member.Moves = append(member.Moves, move)
		}
	}
	if len(member.Moves) < 1 || len(member.Moves) > 4 {
		return Member{}, fmt.Errorf("%s: a row needs 1 to 4 moves, got %d", member.Pokemon, len(member.Moves))
	}
	switch member.Starter {
	case "", "grass", "fire", "water":
	default:
		return Member{}, fmt.Errorf("%s: unknown starter type %q", member.Pokemon, member.Starter)
	}

	return member, nil
}

func parseRoutes(text string) ([]routeBattle, error) {
	var battles []routeBattle
	for n, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "--") {
			continue
		}
		fields := strings.Split(strings.TrimPrefix(trimmed, "--"), "|")
		if len(fields) != 4 {
			return nil, fmt.Errorf("routes line %d: a battle line needs 4 fields, got %d", n+1, len(fields))
		}
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
			if fields[i] == "" {
				return nil, fmt.Errorf("routes line %d: a battle line has an empty field", n+1)
			}
		}
		battles = append(battles, routeBattle{location: fields[0], id: fields[1], kind: fields[2], name: fields[3]})
	}
	if len(battles) == 0 {
		return nil, fmt.Errorf("routes: no battle lines")
	}

	return battles, nil
}

// assignSlugs names each battle after its trainer, numbered in story order
// when the trainer has more than one battle (spec 12, detail 19).
func assignSlugs(battles []Battle) {
	counts := map[string]int{}
	for _, battle := range battles {
		counts[slugify(battle.Name)]++
	}
	seen := map[string]int{}
	for i := range battles {
		base := slugify(battles[i].Name)
		if counts[base] == 1 {
			battles[i].Slug = base
			continue
		}
		seen[base]++
		battles[i].Slug = base + "-" + strconv.Itoa(seen[base])
	}
}

// slugify lowercases a trainer name and joins its words with hyphens:
// "Crasher Wake" is crasher-wake, "Mars & Jupiter" is mars-jupiter.
func slugify(name string) string {
	var b strings.Builder
	hyphen := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if hyphen && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			hyphen = false
			continue
		}
		hyphen = true
	}

	return b.String()
}
