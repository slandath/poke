package pokeapi_test

import (
	"reflect"
	"testing"

	"app/support/pokeapi"
)

func species(name string, generation int, varieties ...string) pokeapi.Species {
	s := pokeapi.Species{Name: name, Generation: generation, ChainID: "1"}
	s.Varieties = append(s.Varieties, pokeapi.Variety{Name: name, IsDefault: true})
	for _, variety := range varieties {
		s.Varieties = append(s.Varieties, pokeapi.Variety{Name: variety})
	}

	return s
}

func levelUp(group string, level int) pokeapi.EvolutionDetail {
	return pokeapi.EvolutionDetail{VersionGroup: group, Trigger: "level-up", MinLevel: level}
}

func useItem(group, item string) pokeapi.EvolutionDetail {
	return pokeapi.EvolutionDetail{VersionGroup: group, Trigger: "use-item", Item: item}
}

func TestNextEvolutionUsesTheOwnVersionGroupFirst(t *testing.T) {
	eevee := species("eevee", 1)
	leafeon := pokeapi.ChainLink{Species: "leafeon", Details: []pokeapi.EvolutionDetail{
		{VersionGroup: "x-y", Trigger: "level-up", Location: "kalos-route-20"},
		{VersionGroup: "omega-ruby-alpha-sapphire", Trigger: "level-up", Location: "petalburg-woods"},
		useItem("sword-shield", "leaf-stone"),
	}}

	cases := map[string]string{
		"x":          "Level up, at Kalos Route 20",
		"omega-ruby": "Level up, at Petalburg Woods",
		"sword":      "Leaf Stone",
		// No entry for Black's own group: the newest group at or before Gen V.
		"black": "",
	}
	for version, want := range cases {
		got, ok := pokeapi.NextEvolution("eevee", true, eevee, leafeon, species("leafeon", 4), version)
		if version == "black" {
			if ok {
				t.Errorf("%s: got %+v, want no evolution (no detail at or before Gen V)", version, got)
			}
			continue
		}
		if !ok || got.Hint != want {
			t.Errorf("%s: got %+v (ok %v), want hint %q", version, got, ok, want)
		}
	}
}

func TestNextEvolutionHidesSpeciesFromLaterGenerations(t *testing.T) {
	golbat := species("golbat", 1)
	crobat := pokeapi.ChainLink{Species: "crobat", Details: []pokeapi.EvolutionDetail{
		{VersionGroup: "gold-silver", Trigger: "level-up", MinHappiness: 220},
	}}

	if got, ok := pokeapi.NextEvolution("golbat", true, golbat, crobat, species("crobat", 2), "red"); ok {
		t.Errorf("Red Golbat evolved into %+v, want nothing", got)
	}
	got, ok := pokeapi.NextEvolution("golbat", true, golbat, crobat, species("crobat", 2), "firered")
	if !ok || got != (pokeapi.Evolution{Name: "crobat", Hint: "Friendship"}) {
		t.Errorf("FireRed Golbat: got %+v (ok %v)", got, ok)
	}
}

func TestNextEvolutionMatchesAlternateForms(t *testing.T) {
	vulpix := species("vulpix", 1, "vulpix-alola")
	ninetales := species("ninetales", 1, "ninetales-alola")
	link := pokeapi.ChainLink{Species: "ninetales", Details: []pokeapi.EvolutionDetail{
		useItem("red-blue", "fire-stone"),
		{VersionGroup: "sun-moon", Trigger: "use-item", Item: "ice-stone", RequiredForm: "vulpix-alola", EvolvedForm: "ninetales-alola"},
	}}

	cases := []struct {
		form      string
		isDefault bool
		version   string
		want      pokeapi.Evolution
	}{
		{"vulpix", true, "sun", pokeapi.Evolution{Name: "ninetales", Hint: "Fire Stone"}},
		{"vulpix-alola", false, "sun", pokeapi.Evolution{Name: "ninetales-alola", Hint: "Ice Stone"}},
		{"vulpix-alola", false, "sword", pokeapi.Evolution{Name: "ninetales-alola", Hint: "Ice Stone"}},
		// Before Gen VII only the Fire Stone entry exists; the suffix still finds the form.
		{"vulpix-alola", false, "firered", pokeapi.Evolution{Name: "ninetales-alola", Hint: "Fire Stone"}},
	}
	for _, tc := range cases {
		got, ok := pokeapi.NextEvolution(tc.form, tc.isDefault, vulpix, link, ninetales, tc.version)
		if !ok || got != tc.want {
			t.Errorf("%s in %s: got %+v (ok %v), want %+v", tc.form, tc.version, got, ok, tc.want)
		}
	}
}

func TestNextEvolutionDropsFormsWithNoMatch(t *testing.T) {
	pikachu := species("pikachu", 1, "pikachu-rock-star")
	raichu := pokeapi.ChainLink{Species: "raichu", Details: []pokeapi.EvolutionDetail{
		{VersionGroup: "red-blue", Trigger: "use-item", Item: "thunder-stone", RequiredForm: "pikachu"},
	}}

	if got, ok := pokeapi.NextEvolution("pikachu-rock-star", false, pikachu, raichu, species("raichu", 1, "raichu-alola"), "sun"); ok {
		t.Errorf("pikachu-rock-star evolved into %+v, want nothing", got)
	}
}

func TestNextEvolutionFollowsRegionalAndFormSpecificDetails(t *testing.T) {
	meowth := species("meowth", 1, "meowth-alola", "meowth-galar")
	persian := pokeapi.ChainLink{Species: "persian", Details: []pokeapi.EvolutionDetail{
		levelUp("red-blue", 28),
		{VersionGroup: "sun-moon", Trigger: "level-up", MinHappiness: 1, RequiredForm: "meowth-alola", EvolvedForm: "persian-alola"},
	}}
	perrserker := pokeapi.ChainLink{Species: "perrserker", Details: []pokeapi.EvolutionDetail{
		{VersionGroup: "sword-shield", Trigger: "level-up", MinLevel: 28, RequiredForm: "meowth-galar"},
	}}
	persianSpecies := species("persian", 1, "persian-alola")
	perrserkerSpecies := species("perrserker", 8)

	if got, ok := pokeapi.NextEvolution("meowth", true, meowth, perrserker, perrserkerSpecies, "sword"); ok {
		t.Errorf("Kanto Meowth evolved into %+v, want no Perrserker", got)
	}
	if got, ok := pokeapi.NextEvolution("meowth-galar", false, meowth, perrserker, perrserkerSpecies, "sword"); !ok || got.Name != "perrserker" {
		t.Errorf("Galarian Meowth: got %+v (ok %v), want perrserker", got, ok)
	}
	if got, ok := pokeapi.NextEvolution("meowth-galar", false, meowth, persian, persianSpecies, "sword"); ok {
		t.Errorf("Galarian Meowth evolved into %+v, want no Persian", got)
	}
	if got, ok := pokeapi.NextEvolution("meowth-alola", false, meowth, persian, persianSpecies, "sun"); !ok || got != (pokeapi.Evolution{Name: "persian-alola", Hint: "Friendship"}) {
		t.Errorf("Alolan Meowth: got %+v (ok %v)", got, ok)
	}

	cubone := species("cubone", 1)
	marowak := pokeapi.ChainLink{Species: "marowak", Details: []pokeapi.EvolutionDetail{
		levelUp("red-blue", 28),
		{VersionGroup: "sun-moon", Trigger: "level-up", MinLevel: 28, TimeOfDay: "night", EvolvedForm: "marowak-alola", Region: "alola"},
	}}
	marowakSpecies := species("marowak", 1, "marowak-alola")
	if got, _ := pokeapi.NextEvolution("cubone", true, cubone, marowak, marowakSpecies, "ultra-sun"); got != (pokeapi.Evolution{Name: "marowak-alola", Hint: "Level 28, night"}) {
		t.Errorf("Cubone in Ultra Sun: got %+v", got)
	}
	if got, _ := pokeapi.NextEvolution("cubone", true, cubone, marowak, marowakSpecies, "sword"); got != (pokeapi.Evolution{Name: "marowak", Hint: "Level 28"}) {
		t.Errorf("Cubone in Sword: got %+v", got)
	}
}

func TestHintText(t *testing.T) {
	cases := []struct {
		detail pokeapi.EvolutionDetail
		want   string
	}{
		{levelUp("red-blue", 16), "Level 16"},
		{useItem("red-blue", "water-stone"), "Water Stone"},
		{pokeapi.EvolutionDetail{Trigger: "trade"}, "Trade"},
		{pokeapi.EvolutionDetail{Trigger: "trade", HeldItem: "metal-coat"}, "Trade holding Metal Coat"},
		{pokeapi.EvolutionDetail{Trigger: "level-up", MinHappiness: 160, TimeOfDay: "day"}, "Friendship, day"},
		{pokeapi.EvolutionDetail{Trigger: "level-up", KnownMove: "ancient-power"}, "Level up, knowing Ancient Power"},
		{pokeapi.EvolutionDetail{Trigger: "level-up", Location: "eterna-forest"}, "Level up, at Eterna Forest"},
		{pokeapi.EvolutionDetail{Trigger: "level-up"}, "Level up"},
		{pokeapi.EvolutionDetail{Trigger: "level-up", Unsupported: true}, ""},
		{pokeapi.EvolutionDetail{Trigger: "shed"}, ""},
	}
	for _, tc := range cases {
		if got := pokeapi.Hint(tc.detail); got != tc.want {
			t.Errorf("Hint(%+v) = %q, want %q", tc.detail, got, tc.want)
		}
	}
}

func TestTitleSlug(t *testing.T) {
	cases := map[string]string{
		"water-stone":    "Water Stone",
		"kalos-route-20": "Kalos Route 20",
		"metal-coat":     "Metal Coat",
		"":               "",
	}
	for slug, want := range cases {
		if got := pokeapi.TitleSlug(slug); got != want {
			t.Errorf("TitleSlug(%q) = %q, want %q", slug, got, want)
		}
	}
}

func TestBuildFamilyListsStagesInTheGame(t *testing.T) {
	chain := pokeapi.ChainLink{Species: "pichu", EvolvesTo: []pokeapi.ChainLink{
		{Species: "pikachu", Details: []pokeapi.EvolutionDetail{{VersionGroup: "gold-silver", Trigger: "level-up", MinHappiness: 220}},
			EvolvesTo: []pokeapi.ChainLink{
				{Species: "raichu", Details: []pokeapi.EvolutionDetail{useItem("red-blue", "thunder-stone")}},
			}},
	}}
	all := map[string]pokeapi.Species{
		"pichu":   species("pichu", 2),
		"pikachu": species("pikachu", 1),
		"raichu":  species("raichu", 1),
	}

	got := pokeapi.BuildFamily(chain, all, "pikachu", "pikachu", "red")
	want := []pokeapi.FamilyStage{
		{Name: "pikachu", Current: true},
		{Name: "raichu", From: "pikachu", Hint: "Thunder Stone"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Red family = %+v, want %+v", got, want)
	}

	got = pokeapi.BuildFamily(chain, all, "pikachu", "pikachu", "gold")
	if len(got) != 3 || got[0].Name != "pichu" || got[1] != (pokeapi.FamilyStage{Name: "pikachu", From: "pichu", Hint: "Friendship", Current: true}) {
		t.Errorf("Gold family = %+v", got)
	}
}

func TestVersionTablesCoverEveryGame(t *testing.T) {
	for _, version := range pokeapi.GameVersions {
		group, ok := pokeapi.VersionGroups[version]
		if !ok {
			t.Errorf("%s has no version group", version)
			continue
		}
		if pokeapi.VersionGroupGenerations[group] != pokeapi.VersionGeneration(version) {
			t.Errorf("%s: group %s is Gen %d, game is Gen %d", version, group, pokeapi.VersionGroupGenerations[group], pokeapi.VersionGeneration(version))
		}
		if _, ok := pokeapi.VersionGroupRegions[group]; !ok {
			t.Errorf("group %s has no regions entry", group)
		}
	}
}
