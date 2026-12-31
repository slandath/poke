package prep_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"app/resources"
	"app/support/prep"
)

func bdsp(t *testing.T) *prep.Game {
	t.Helper()
	catalog, err := prep.Load(resources.Prep)
	if err != nil {
		t.Fatalf("checked-in prep data does not parse: %v", err)
	}
	game, ok := catalog.ForVersion("brilliant-diamond")
	if !ok {
		t.Fatal("no prep data for brilliant-diamond")
	}

	return game
}

func TestCheckedInDataParsesForBothVersions(t *testing.T) {
	catalog, err := prep.Load(resources.Prep)
	if err != nil {
		t.Fatal(err)
	}
	bd, ok := catalog.ForVersion("brilliant-diamond")
	if !ok {
		t.Fatal("no data for brilliant-diamond")
	}
	sp, ok := catalog.ForVersion("shining-pearl")
	if !ok {
		t.Fatal("no data for shining-pearl")
	}
	if bd != sp {
		t.Fatal("Brilliant Diamond and Shining Pearl should share one data set")
	}
	if _, ok := catalog.ForVersion("firered"); ok {
		t.Fatal("firered has no prep data")
	}
	if got := len(bd.Battles); got != 27 {
		t.Fatalf("battles = %d, want 27", got)
	}
}

func TestStoryOrderAndStableSlugs(t *testing.T) {
	var slugs []string
	for _, battle := range bdsp(t).Battles {
		slugs = append(slugs, battle.Slug)
	}
	want := []string{
		"barry-1", "barry-2", "roark", "mars-1", "gardenia", "jupiter", "barry-3",
		"maylene", "crasher-wake", "barry-4", "fantina", "barry-5", "byron",
		"saturn-1", "mars-2", "candice", "cyrus-1", "saturn-2", "mars-jupiter",
		"cyrus-2", "volkner", "barry-6", "aaron", "bertha", "flint", "lucian",
		"cynthia",
	}
	if !slices.Equal(slugs, want) {
		t.Fatalf("story order:\n got %v\nwant %v", slugs, want)
	}
}

func TestBattleDetails(t *testing.T) {
	game := bdsp(t)
	cases := []struct {
		slug, name, location, badge string
		kind                        prep.Kind
		double                      bool
	}{
		{"barry-1", "Barry", "Route 201", "Rival", prep.KindRival, false},
		{"roark", "Roark", "Oreburgh Gym", "Gym 1", prep.KindGym, false},
		{"volkner", "Volkner", "Sunyshore Gym", "Gym 8", prep.KindGym, false},
		{"mars-1", "Mars", "Valley Windworks", "Team Galactic", prep.KindVillain, false},
		{"saturn-1", "Saturn", "Lake Valor", "Team Galactic", prep.KindVillain, false},
		{"mars-jupiter", "Mars & Jupiter", "Spear Pillar", "Team Galactic", prep.KindVillain, true},
		{"aaron", "Aaron", "Elite Four", "Elite Four", prep.KindEliteFour, false},
		{"cynthia", "Cynthia", "Champion", "Champion", prep.KindChampion, false},
	}
	for _, tc := range cases {
		battle, _, ok := game.Find(tc.slug)
		if !ok {
			t.Fatalf("%s not found", tc.slug)
		}
		if battle.Name != tc.name || battle.Location != tc.location || battle.Badge() != tc.badge || battle.Kind != tc.kind || battle.Double != tc.double {
			t.Errorf("%s = %q at %q, %q, %q, double %v", tc.slug, battle.Name, battle.Location, battle.Badge(), battle.Kind, battle.Double)
		}
	}
	if _, _, ok := game.Find("giovanni"); ok {
		t.Error("an unknown slug should not be found")
	}
}

func TestEveryRowIsValid(t *testing.T) {
	for _, battle := range bdsp(t).Battles {
		if len(battle.Roster) == 0 {
			t.Errorf("%s has no Pokémon", battle.Slug)
		}
		for _, member := range battle.Roster {
			if member.Level < 1 || member.Level > 100 {
				t.Errorf("%s: %s level %d", battle.Slug, member.Pokemon, member.Level)
			}
			if len(member.Moves) < 1 || len(member.Moves) > 4 {
				t.Errorf("%s: %s has %d moves", battle.Slug, member.Pokemon, len(member.Moves))
			}
		}
	}
}

func TestRoarkRoster(t *testing.T) {
	roark, _, _ := bdsp(t).Find("roark")
	var got []string
	for _, member := range roark.Team("") {
		got = append(got, member.Pokemon)
	}
	if !slices.Equal(got, []string{"geodude", "onix", "cranidos"}) {
		t.Fatalf("Roark's team = %v", got)
	}
	if target := roark.LevelTarget(""); target != 14 {
		t.Fatalf("Roark's level target = %d, want 14", target)
	}
	if roark.HasStarterRows() {
		t.Fatal("Roark's team doesn't depend on the starter")
	}
}

func TestStarterFilterAndLevelTargets(t *testing.T) {
	game := bdsp(t)
	barry, _, _ := game.Find("barry-6")
	if !barry.HasStarterRows() {
		t.Fatal("Barry's team depends on the starter")
	}

	names := func(members []prep.Member) []string {
		var out []string
		for _, member := range members {
			out = append(out, member.Pokemon)
		}
		return out
	}
	cases := []struct {
		starter string
		team    []string
		target  int
	}{
		{"", []string{"staraptor", "heracross", "snorlax"}, 55},
		{"turtwig", []string{"staraptor", "heracross", "snorlax", "roserade", "floatzel", "infernape"}, 55},
		{"chimchar", []string{"staraptor", "heracross", "snorlax", "roserade", "rapidash", "empoleon"}, 55},
		{"piplup", []string{"staraptor", "heracross", "snorlax", "floatzel", "rapidash", "torterra"}, 55},
	}
	for _, tc := range cases {
		starterType := ""
		if tc.starter != "" {
			starter, ok := game.Starter(tc.starter)
			if !ok {
				t.Fatalf("starter %s not found", tc.starter)
			}
			starterType = starter.Type
		}
		if got := names(barry.Team(starterType)); !slices.Equal(got, tc.team) {
			t.Errorf("starter %q: team %v, want %v", tc.starter, got, tc.team)
		}
		if got := barry.LevelTarget(starterType); got != tc.target {
			t.Errorf("starter %q: target %d, want %d", tc.starter, got, tc.target)
		}
	}

	first, _, _ := game.Find("barry-1")
	if got := first.Team(""); len(got) != 0 {
		t.Errorf("Route 201 with no starter = %v, want nobody", names(got))
	}
	if got := first.LevelTarget(""); got != 5 {
		t.Errorf("Route 201 target with no starter = %d, want 5", got)
	}
	if got := names(first.Team("grass")); !slices.Equal(got, []string{"chimchar"}) {
		t.Errorf("Route 201 with Turtwig = %v, want chimchar", got)
	}
	if _, ok := game.Starter("pikachu"); ok {
		t.Error("an unknown starter should not be found")
	}
}

func TestStarterChangesTheTarget(t *testing.T) {
	// Barry's Route 203 starter is Lv 9; Starly is Lv 7.
	barry, _, _ := bdsp(t).Find("barry-2")
	if got := barry.LevelTarget(""); got != 9 {
		t.Fatalf("no starter: %d, want 9 (highest among all variants)", got)
	}
	if got := barry.LevelTarget("fire"); got != 9 {
		t.Fatalf("Chimchar: %d, want 9", got)
	}
}

func TestParseRejectsMismatchedFiles(t *testing.T) {
	league := "--1|Roark|rock|x\ngeodude|12|tackle|rock-head\n\n--2|Gardenia|grass|x\ncherubi|19|growth|chlorophyll\n"
	cases := map[string]struct{ league, routes string }{
		"missing from routes": {league, "--Oreburgh Gym|1|gym-leader|Roark\n"},
		"missing from league": {league, "--Oreburgh Gym|1|gym-leader|Roark\n--Eterna Gym|2|gym-leader|Gardenia\n--Somewhere|3|gym-leader|Maylene\n"},
		"twice in routes":     {league, "--Oreburgh Gym|1|gym-leader|Roark\n--Eterna Gym|2|gym-leader|Gardenia\n--Oreburgh Gym|1|gym-leader|Roark\n"},
		"names differ":        {league, "--Oreburgh Gym|1|gym-leader|Roark\n--Eterna Gym|2|gym-leader|Erika\n"},
		"bad level":           {"--1|Roark|rock|x\ngeodude|101|tackle|rock-head\n", "--Oreburgh Gym|1|gym-leader|Roark\n"},
		"too many moves":      {"--1|Roark|rock|x\ngeodude|12|a,b,c,d,e|rock-head\n", "--Oreburgh Gym|1|gym-leader|Roark\n"},
		"no moves":            {"--1|Roark|rock|x\ngeodude|12||rock-head\n", "--Oreburgh Gym|1|gym-leader|Roark\n"},
		"bad starter":         {"--b1|Barry||x\nchimchar|9|scratch|blaze||electric\n", "--Route 203|b1|rival|Barry\n"},
		"unknown type":        {"--1|Roark|rock|x\ngeodude|12|tackle|rock-head\n", "--Oreburgh Gym|1|boss|Roark\n"},
		"empty roster":        {"--1|Roark|rock|x\n", "--Oreburgh Gym|1|gym-leader|Roark\n"},
	}
	for name, tc := range cases {
		if _, err := prep.Parse(tc.league, tc.routes); err == nil {
			t.Errorf("%s: want a parse error", name)
		}
	}
	if _, err := prep.Parse(league, "--Oreburgh Gym|1|gym-leader|Roark\n--Eterna Gym|2|gym-leader|Gardenia\n"); err != nil {
		t.Fatalf("valid files: %v", err)
	}
}

func TestSourceNamesUpstreamCommitAndChanges(t *testing.T) {
	source, err := fs.ReadFile(resources.Prep, "bdsp/SOURCE.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	for _, want := range []string{"domtronn/nuzlocke.data", "baf5df5a00b5f0772a9e5c9867ec9fe6b2891278", "Route 201", "Lake Valor", "double", "Valley Windworks"} {
		if !strings.Contains(text, want) {
			t.Errorf("SOURCE.md should mention %q", want)
		}
	}
}
