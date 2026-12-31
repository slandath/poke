// Package pokeapi fetches Pokemon data from PokeAPI and computes
// type match-ups with the same multiplicative rules as the old app.
package pokeapi

import (
	"slices"
	"strings"
)

// DefaultBaseURL is the PokeAPI root used when POKE_API_BASE_URL is unset.
const DefaultBaseURL = "https://pokeapi.co/api/v2"

// Game versions: static snapshot of PokeAPI version slugs.
// Static validation avoids a server-side PokeAPI dependency on every write.
var GameVersions = []string{
	"red",
	"blue",
	"yellow",
	"gold",
	"silver",
	"crystal",
	"ruby",
	"sapphire",
	"emerald",
	"firered",
	"leafgreen",
	"diamond",
	"pearl",
	"platinum",
	"heartgold",
	"soulsilver",
	"black",
	"white",
	"colosseum",
	"xd",
	"black-2",
	"white-2",
	"x",
	"y",
	"omega-ruby",
	"alpha-sapphire",
	"sun",
	"moon",
	"ultra-sun",
	"ultra-moon",
	"lets-go-pikachu",
	"lets-go-eevee",
	"sword",
	"shield",
	"the-isle-of-armor-sword",
	"the-crown-tundra-sword",
	"brilliant-diamond",
	"shining-pearl",
	"legends-arceus",
	"scarlet",
	"violet",
	"the-teal-mask-scarlet",
	"the-indigo-disk-scarlet",
	"red-japan",
	"green-japan",
	"blue-japan",
	"legends-za",
	"mega-dimension",
	"champions",
	"the-isle-of-armor-shield",
	"the-crown-tundra-shield",
	"the-teal-mask-violet",
	"the-indigo-disk-violet",
}

// gameVersionLabels holds the display name for every slug in GameVersions.
// Slugs stay lowercase for PokeAPI requests; labels are the proper nouns
// shown in the UI.
var gameVersionLabels = map[string]string{
	"red":                      "Red",
	"blue":                     "Blue",
	"yellow":                   "Yellow",
	"gold":                     "Gold",
	"silver":                   "Silver",
	"crystal":                  "Crystal",
	"ruby":                     "Ruby",
	"sapphire":                 "Sapphire",
	"emerald":                  "Emerald",
	"firered":                  "FireRed",
	"leafgreen":                "LeafGreen",
	"diamond":                  "Diamond",
	"pearl":                    "Pearl",
	"platinum":                 "Platinum",
	"heartgold":                "HeartGold",
	"soulsilver":               "SoulSilver",
	"black":                    "Black",
	"white":                    "White",
	"colosseum":                "Colosseum",
	"xd":                       "XD",
	"black-2":                  "Black 2",
	"white-2":                  "White 2",
	"x":                        "X",
	"y":                        "Y",
	"omega-ruby":               "Omega Ruby",
	"alpha-sapphire":           "Alpha Sapphire",
	"sun":                      "Sun",
	"moon":                     "Moon",
	"ultra-sun":                "Ultra Sun",
	"ultra-moon":               "Ultra Moon",
	"lets-go-pikachu":          "Let's Go, Pikachu!",
	"lets-go-eevee":            "Let's Go, Eevee!",
	"sword":                    "Sword",
	"shield":                   "Shield",
	"the-isle-of-armor-sword":  "The Isle of Armor (Sword)",
	"the-crown-tundra-sword":   "The Crown Tundra (Sword)",
	"brilliant-diamond":        "Brilliant Diamond",
	"shining-pearl":            "Shining Pearl",
	"legends-arceus":           "Legends: Arceus",
	"scarlet":                  "Scarlet",
	"violet":                   "Violet",
	"the-teal-mask-scarlet":    "The Teal Mask (Scarlet)",
	"the-indigo-disk-scarlet":  "The Indigo Disk (Scarlet)",
	"red-japan":                "Red (Japan)",
	"green-japan":              "Green (Japan)",
	"blue-japan":               "Blue (Japan)",
	"legends-za":               "Legends: Z-A",
	"mega-dimension":           "Mega Dimension",
	"champions":                "Champions",
	"the-isle-of-armor-shield": "The Isle of Armor (Shield)",
	"the-crown-tundra-shield":  "The Crown Tundra (Shield)",
	"the-teal-mask-violet":     "The Teal Mask (Violet)",
	"the-indigo-disk-violet":   "The Indigo Disk (Violet)",
}

// DefaultGameVersion is the version pre-existing teams were backfilled to.
const DefaultGameVersion = "red"

// GameVersionLabel returns the display name for a version slug. Unknown slugs
// are returned unchanged so a missing label never hides a value.
func GameVersionLabel(slug string) string {
	if label, ok := gameVersionLabels[slug]; ok {
		return label
	}

	return slug
}

// NormalizeVersion lowercases and trims a version slug, returning "" when
// the slug is not in the allowlist.
func NormalizeVersion(input string) string {
	slug := strings.ToLower(strings.TrimSpace(input))
	if slug == "" || !slices.Contains(GameVersions, slug) {
		return ""
	}

	return slug
}

// GameGeneration is a display group of version slugs for the game picker.
type GameGeneration struct {
	Name     string
	Versions []string
}

// GameGenerations groups every slug in GameVersions by generation, oldest
// first, for the Teams game picker (spec 05). Display only: validation still
// uses GameVersions.
var GameGenerations = []GameGeneration{
	{Name: "Generation I", Versions: []string{"red", "blue", "yellow", "red-japan", "green-japan", "blue-japan"}},
	{Name: "Generation II", Versions: []string{"gold", "silver", "crystal"}},
	{Name: "Generation III", Versions: []string{"ruby", "sapphire", "emerald", "firered", "leafgreen", "colosseum", "xd"}},
	{Name: "Generation IV", Versions: []string{"diamond", "pearl", "platinum", "heartgold", "soulsilver"}},
	{Name: "Generation V", Versions: []string{"black", "white", "black-2", "white-2"}},
	{Name: "Generation VI", Versions: []string{"x", "y", "omega-ruby", "alpha-sapphire"}},
	{Name: "Generation VII", Versions: []string{"sun", "moon", "ultra-sun", "ultra-moon", "lets-go-pikachu", "lets-go-eevee"}},
	{Name: "Generation VIII", Versions: []string{"sword", "shield", "the-isle-of-armor-sword", "the-isle-of-armor-shield", "the-crown-tundra-sword", "the-crown-tundra-shield", "brilliant-diamond", "shining-pearl", "legends-arceus"}},
	{Name: "Generation IX", Versions: []string{"scarlet", "violet", "the-teal-mask-scarlet", "the-teal-mask-violet", "the-indigo-disk-scarlet", "the-indigo-disk-violet", "legends-za", "mega-dimension", "champions"}},
}

// VersionGeneration returns a version's generation number (1 for Generation I),
// or 0 for a slug outside GameGenerations.
func VersionGeneration(version string) int {
	for i, generation := range GameGenerations {
		if slices.Contains(generation.Versions, version) {
			return i + 1
		}
	}

	return 0
}

// VersionGroups maps every slug in GameVersions to its PokeAPI version group
// (static snapshot of /version-group, 2026-12-31). Evolution details are keyed
// by version group, so hints pick the team's own game first (spec 09).
var VersionGroups = map[string]string{
	"red":                      "red-blue",
	"blue":                     "red-blue",
	"yellow":                   "yellow",
	"red-japan":                "red-green-japan",
	"green-japan":              "red-green-japan",
	"blue-japan":               "blue-japan",
	"gold":                     "gold-silver",
	"silver":                   "gold-silver",
	"crystal":                  "crystal",
	"ruby":                     "ruby-sapphire",
	"sapphire":                 "ruby-sapphire",
	"emerald":                  "emerald",
	"firered":                  "firered-leafgreen",
	"leafgreen":                "firered-leafgreen",
	"colosseum":                "colosseum",
	"xd":                       "xd",
	"diamond":                  "diamond-pearl",
	"pearl":                    "diamond-pearl",
	"platinum":                 "platinum",
	"heartgold":                "heartgold-soulsilver",
	"soulsilver":               "heartgold-soulsilver",
	"black":                    "black-white",
	"white":                    "black-white",
	"black-2":                  "black-2-white-2",
	"white-2":                  "black-2-white-2",
	"x":                        "x-y",
	"y":                        "x-y",
	"omega-ruby":               "omega-ruby-alpha-sapphire",
	"alpha-sapphire":           "omega-ruby-alpha-sapphire",
	"sun":                      "sun-moon",
	"moon":                     "sun-moon",
	"ultra-sun":                "ultra-sun-ultra-moon",
	"ultra-moon":               "ultra-sun-ultra-moon",
	"lets-go-pikachu":          "lets-go-pikachu-lets-go-eevee",
	"lets-go-eevee":            "lets-go-pikachu-lets-go-eevee",
	"sword":                    "sword-shield",
	"shield":                   "sword-shield",
	"the-isle-of-armor-sword":  "the-isle-of-armor",
	"the-isle-of-armor-shield": "the-isle-of-armor",
	"the-crown-tundra-sword":   "the-crown-tundra",
	"the-crown-tundra-shield":  "the-crown-tundra",
	"brilliant-diamond":        "brilliant-diamond-shining-pearl",
	"shining-pearl":            "brilliant-diamond-shining-pearl",
	"legends-arceus":           "legends-arceus",
	"scarlet":                  "scarlet-violet",
	"violet":                   "scarlet-violet",
	"the-teal-mask-scarlet":    "the-teal-mask",
	"the-teal-mask-violet":     "the-teal-mask",
	"the-indigo-disk-scarlet":  "the-indigo-disk",
	"the-indigo-disk-violet":   "the-indigo-disk",
	"legends-za":               "legends-za",
	"mega-dimension":           "mega-dimension",
	"champions":                "champions",
}

// VersionGroupGenerations maps each PokeAPI version group to its generation
// number (static snapshot, 2026-12-31).
var VersionGroupGenerations = map[string]int{
	"red-blue": 1, "yellow": 1, "red-green-japan": 1, "blue-japan": 1,
	"gold-silver": 2, "crystal": 2,
	"ruby-sapphire": 3, "emerald": 3, "firered-leafgreen": 3, "colosseum": 3, "xd": 3,
	"diamond-pearl": 4, "platinum": 4, "heartgold-soulsilver": 4,
	"black-white": 5, "black-2-white-2": 5,
	"x-y": 6, "omega-ruby-alpha-sapphire": 6,
	"sun-moon": 7, "ultra-sun-ultra-moon": 7, "lets-go-pikachu-lets-go-eevee": 7,
	"sword-shield": 8, "the-isle-of-armor": 8, "the-crown-tundra": 8, "brilliant-diamond-shining-pearl": 8, "legends-arceus": 8,
	"scarlet-violet": 9, "the-teal-mask": 9, "the-indigo-disk": 9, "legends-za": 9, "mega-dimension": 9, "champions": 9,
}

// VersionGroupRegions maps each PokeAPI version group to the regions it is set
// in (static snapshot, 2026-12-31). Regional evolutions, such as Cubone into
// Alolan Marowak, apply only in games set in that region.
var VersionGroupRegions = map[string][]string{
	"red-blue": {"kanto"}, "yellow": {"kanto"}, "red-green-japan": {"kanto"}, "blue-japan": {"kanto"},
	"gold-silver": {"kanto", "johto"}, "crystal": {"kanto", "johto"},
	"ruby-sapphire": {"hoenn"}, "emerald": {"hoenn"}, "firered-leafgreen": {"kanto"}, "colosseum": {"orre"}, "xd": {"orre"},
	"diamond-pearl": {"sinnoh"}, "platinum": {"sinnoh"}, "heartgold-soulsilver": {"kanto", "johto"},
	"black-white": {"unova"}, "black-2-white-2": {"unova"},
	"x-y": {"kalos"}, "omega-ruby-alpha-sapphire": {"hoenn"},
	"sun-moon": {"alola"}, "ultra-sun-ultra-moon": {"alola"}, "lets-go-pikachu-lets-go-eevee": {"kanto"},
	"sword-shield": {"galar"}, "the-isle-of-armor": {"galar"}, "the-crown-tundra": {"galar"}, "brilliant-diamond-shining-pearl": {"sinnoh"}, "legends-arceus": {"hisui"},
	"scarlet-violet": {"paldea"}, "the-teal-mask": {"paldea"}, "the-indigo-disk": {"paldea"}, "legends-za": {"kalos"}, "mega-dimension": {"kalos"}, "champions": {},
}
