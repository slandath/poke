package pokeapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
)

// Species is the subset of GET /pokemon-species/{name} that evolutions use.
type Species struct {
	Name       string
	Generation int
	// ChainID is the evolution chain's id, or "" when the species has none.
	ChainID   string
	Varieties []Variety
}

// Variety is one Pokemon (form) of a species.
type Variety struct {
	Name      string
	IsDefault bool
}

// DefaultVariety returns the species' default Pokemon name, which can differ
// from the species name (wormadam → wormadam-plant).
func (s Species) DefaultVariety() string {
	for _, variety := range s.Varieties {
		if variety.IsDefault {
			return variety.Name
		}
	}

	return s.Name
}

// HasVariety reports whether name is one of the species' Pokemon.
func (s Species) HasVariety(name string) bool {
	for _, variety := range s.Varieties {
		if variety.Name == name {
			return true
		}
	}

	return false
}

// ChainLink is one stage of an evolution chain. Details say how the previous
// stage evolves into this one, one entry per version group or condition.
type ChainLink struct {
	Species   string
	Details   []EvolutionDetail
	EvolvesTo []ChainLink
}

// find returns the chain link for species, searching the whole tree.
func (link ChainLink) find(species string) (ChainLink, bool) {
	if link.Species == species {
		return link, true
	}
	for _, next := range link.EvolvesTo {
		if found, ok := next.find(species); ok {
			return found, true
		}
	}

	return ChainLink{}, false
}

// EvolutionDetail is one way to evolve, from PokeAPI's evolution_details.
type EvolutionDetail struct {
	VersionGroup string
	Trigger      string
	MinLevel     int
	Item         string
	HeldItem     string
	MinHappiness int
	TimeOfDay    string
	KnownMove    string
	Location     string
	// RequiredForm limits the detail to one form (meowth-galar → perrserker).
	RequiredForm string
	// EvolvedForm names the form it evolves into (cubone → marowak-alola).
	EvolvedForm string
	// Region limits the detail to games set in that region.
	Region string
	// Unsupported marks a condition the hint text doesn't cover, such as
	// affection or rain, so the hint is left out rather than half right.
	Unsupported bool
}

// Evolution is one next stage a team member can evolve into.
type Evolution struct {
	// Name is the target Pokemon's slug, such as ninetales-alola.
	Name string
	Hint string
}

// FamilyStage is one stage of an evolution family as Lookup shows it.
type FamilyStage struct {
	// Name is the stage's Pokemon slug: the default form, or the looked-up
	// Pokemon's own form for the current stage.
	Name string
	// From is the previous stage's Pokemon slug, "" for a first stage.
	From    string
	Hint    string
	Current bool
}

type speciesPayload struct {
	Name           string   `json:"name"`
	Generation     namedRef `json:"generation"`
	EvolutionChain *struct {
		URL string `json:"url"`
	} `json:"evolution_chain"`
	Varieties []struct {
		IsDefault bool     `json:"is_default"`
		Pokemon   namedRef `json:"pokemon"`
	} `json:"varieties"`
}

type chainPayload struct {
	Chain chainLinkPayload `json:"chain"`
}

type chainLinkPayload struct {
	Species          namedRef           `json:"species"`
	EvolutionDetails []json.RawMessage  `json:"evolution_details"`
	EvolvesTo        []chainLinkPayload `json:"evolves_to"`
}

type detailPayload struct {
	VersionGroup        *namedRef `json:"version_group"`
	Trigger             *namedRef `json:"trigger"`
	MinLevel            *int      `json:"min_level"`
	Item                *namedRef `json:"item"`
	HeldItem            *namedRef `json:"held_item"`
	MinHappiness        *int      `json:"min_happiness"`
	TimeOfDay           string    `json:"time_of_day"`
	KnownMove           *namedRef `json:"known_move"`
	Location            *namedRef `json:"location"`
	RequiredPokemonForm *namedRef `json:"required_pokemon_form"`
	EvolvedPokemonForm  *namedRef `json:"evolved_pokemon_form"`
	Region              *namedRef `json:"region"`
}

// supportedDetailFields are the evolution_details keys the app reads. Any
// other key with a value set marks the detail Unsupported.
var supportedDetailFields = map[string]bool{
	"version_group": true, "trigger": true, "min_level": true, "item": true,
	"held_item": true, "min_happiness": true, "time_of_day": true,
	"known_move": true, "location": true, "required_pokemon_form": true,
	"evolved_pokemon_form": true, "region": true, "is_default": true,
}

var romanGenerations = map[string]int{
	"i": 1, "ii": 2, "iii": 3, "iv": 4, "v": 5, "vi": 6, "vii": 7, "viii": 8, "ix": 9, "x": 10,
}

// SpeciesCached fetches a species through the cache (spec 09, detail 17).
func SpeciesCached(ctx context.Context, baseURL, name string) (Species, error) {
	query := strings.ToLower(strings.TrimSpace(name))

	return cache.Remember(ctx, "pokeapi:species:"+query, cacheTTL,
		func(ctx context.Context) (Species, error) {
			return fetchSpecies(ctx, baseURL, query)
		})
}

// ChainCached fetches an evolution chain by id through the cache.
func ChainCached(ctx context.Context, baseURL, id string) (ChainLink, error) {
	return cache.Remember(ctx, "pokeapi:evolution-chain:"+id, cacheTTL,
		func(ctx context.Context) (ChainLink, error) {
			return fetchChain(ctx, baseURL, id)
		})
}

func fetchSpecies(ctx context.Context, baseURL, name string) (Species, error) {
	if name == "" {
		return Species{}, ErrNotFound
	}

	payload, err := getJSON[speciesPayload](ctx, baseURL+"/pokemon-species/"+url.PathEscape(name), "species "+name)
	if err != nil {
		return Species{}, err
	}

	species := Species{
		Name:       payload.Name,
		Generation: romanGenerations[strings.TrimPrefix(payload.Generation.Name, "generation-")],
	}
	if payload.EvolutionChain != nil {
		species.ChainID = chainID(payload.EvolutionChain.URL)
	}
	for _, variety := range payload.Varieties {
		species.Varieties = append(species.Varieties, Variety{Name: variety.Pokemon.Name, IsDefault: variety.IsDefault})
	}

	return species, nil
}

func fetchChain(ctx context.Context, baseURL, id string) (ChainLink, error) {
	if id == "" {
		return ChainLink{}, ErrNotFound
	}

	payload, err := getJSON[chainPayload](ctx, baseURL+"/evolution-chain/"+url.PathEscape(id), "evolution chain "+id)
	if err != nil {
		return ChainLink{}, err
	}

	return convertLink(payload.Chain)
}

func getJSON[T any](ctx context.Context, endpoint, what string) (T, error) {
	var zero T

	res, err := httpclient.Get(ctx, endpoint)
	if err != nil {
		return zero, fmt.Errorf("pokeapi %s: %w", what, err)
	}
	if res.Status == 404 {
		return zero, ErrNotFound
	}
	if res.Status == 429 {
		return zero, fmt.Errorf("pokeapi %s: status %d: %w", what, res.Status, ErrRateLimited)
	}
	if res.Status < 200 || res.Status > 299 {
		return zero, fmt.Errorf("pokeapi %s: status %d", what, res.Status)
	}

	payload, err := res.JSON[T]()
	if err != nil {
		return zero, fmt.Errorf("pokeapi %s: %w", what, err)
	}

	return payload, nil
}

// chainID takes the id from a chain URL such as
// https://pokeapi.co/api/v2/evolution-chain/67/, so the fetch goes through
// BaseURL like every other request.
func chainID(rawURL string) string {
	parts := strings.Split(strings.Trim(rawURL, "/"), "/")
	id := parts[len(parts)-1]
	if _, err := strconv.Atoi(id); err != nil {
		return ""
	}

	return id
}

func convertLink(payload chainLinkPayload) (ChainLink, error) {
	link := ChainLink{Species: payload.Species.Name}
	for _, raw := range payload.EvolutionDetails {
		detail, err := convertDetail(raw)
		if err != nil {
			return ChainLink{}, err
		}
		link.Details = append(link.Details, detail)
	}
	for _, next := range payload.EvolvesTo {
		converted, err := convertLink(next)
		if err != nil {
			return ChainLink{}, err
		}
		link.EvolvesTo = append(link.EvolvesTo, converted)
	}

	return link, nil
}

func convertDetail(raw json.RawMessage) (EvolutionDetail, error) {
	var payload detailPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return EvolutionDetail{}, fmt.Errorf("pokeapi evolution detail: %w", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return EvolutionDetail{}, fmt.Errorf("pokeapi evolution detail: %w", err)
	}

	detail := EvolutionDetail{
		VersionGroup: refName(payload.VersionGroup),
		Trigger:      refName(payload.Trigger),
		Item:         refName(payload.Item),
		HeldItem:     refName(payload.HeldItem),
		TimeOfDay:    payload.TimeOfDay,
		KnownMove:    refName(payload.KnownMove),
		Location:     refName(payload.Location),
		RequiredForm: refName(payload.RequiredPokemonForm),
		EvolvedForm:  refName(payload.EvolvedPokemonForm),
		Region:       refName(payload.Region),
	}
	if payload.MinLevel != nil {
		detail.MinLevel = *payload.MinLevel
	}
	if payload.MinHappiness != nil {
		detail.MinHappiness = *payload.MinHappiness
	}
	for key, value := range fields {
		if !supportedDetailFields[key] && isSet(value) {
			detail.Unsupported = true
		}
	}

	return detail, nil
}

func refName(ref *namedRef) string {
	if ref == nil {
		return ""
	}

	return ref.Name
}

// isSet treats null, false, "", 0, [] and {} as an unset condition.
func isSet(value json.RawMessage) bool {
	switch string(bytes.TrimSpace(value)) {
	case "", "null", "false", `""`, "0", "[]", "{}":
		return false
	}

	return true
}

// Evolutions returns the next stages a Pokemon can evolve into in version
// (spec 09, detail 15). An error means PokeAPI data couldn't be loaded, so
// callers hide the evolve control.
func Evolutions(ctx context.Context, baseURL string, pokemon Pokemon, version string) ([]Evolution, error) {
	if pokemon.Species == "" {
		return nil, nil
	}

	species, err := SpeciesCached(ctx, baseURL, pokemon.Species)
	if err != nil {
		return nil, err
	}
	if species.ChainID == "" {
		return nil, nil
	}
	chain, err := ChainCached(ctx, baseURL, species.ChainID)
	if err != nil {
		return nil, err
	}
	node, ok := chain.find(species.Name)
	if !ok {
		return nil, nil
	}

	form := strings.ToLower(pokemon.Name)
	var evolutions []Evolution
	for _, next := range node.EvolvesTo {
		nextSpecies, err := SpeciesCached(ctx, baseURL, next.Species)
		if err != nil {
			return nil, err
		}
		if evolution, ok := NextEvolution(form, pokemon.IsDefault, species, next, nextSpecies, version); ok {
			evolutions = append(evolutions, evolution)
		}
	}

	return evolutions, nil
}

// NextEvolution decides whether the Pokemon form (a slug, such as
// vulpix-alola) of species can evolve into the next chain stage in version,
// and into which Pokemon. Pure for testing.
func NextEvolution(form string, isDefault bool, species Species, next ChainLink, nextSpecies Species, version string) (Evolution, bool) {
	generation := VersionGeneration(version)
	if generation == 0 || nextSpecies.Generation == 0 || nextSpecies.Generation > generation {
		return Evolution{}, false
	}

	detail, ok := chooseDetail(next.Details, form, isDefault, version, true)
	if !ok {
		return Evolution{}, false
	}

	target, ok := evolutionTarget(form, isDefault, species, detail, nextSpecies)
	if !ok {
		return Evolution{}, false
	}

	return Evolution{Name: target, Hint: Hint(detail)}, true
}

// evolutionTarget picks the Pokemon a form evolves into: the form the detail
// names, else the default form for a default member or a form-specific
// detail, else the variety with the member's form suffix (spec 09,
// decision 11).
func evolutionTarget(form string, isDefault bool, species Species, detail EvolutionDetail, nextSpecies Species) (string, bool) {
	if detail.EvolvedForm != "" && nextSpecies.HasVariety(detail.EvolvedForm) {
		return detail.EvolvedForm, true
	}
	if isDefault || detail.RequiredForm == form {
		return nextSpecies.DefaultVariety(), true
	}

	suffix, ok := strings.CutPrefix(form, species.Name+"-")
	if !ok {
		return "", false
	}
	candidate := nextSpecies.Name + "-" + suffix
	if !nextSpecies.HasVariety(candidate) {
		return "", false
	}

	return candidate, true
}

// chooseDetail picks the evolution detail that applies to form in version:
// form- or region-specific details first, then the team's own version group,
// then the newest version group at or before the game's generation, then the
// first listed (spec 09, detail 16). checkForm false ignores RequiredForm, for
// Lookup's family view.
func chooseDetail(details []EvolutionDetail, form string, isDefault bool, version string, checkForm bool) (EvolutionDetail, bool) {
	generation := VersionGeneration(version)
	group := VersionGroups[version]

	best := -1
	var bestKey [3]int
	for i, detail := range details {
		detailGeneration := 0
		if detail.VersionGroup != "" {
			var known bool
			detailGeneration, known = VersionGroupGenerations[detail.VersionGroup]
			if !known || detailGeneration > generation {
				continue
			}
		}
		if checkForm && detail.RequiredForm != "" && detail.RequiredForm != form {
			continue
		}
		if detail.Region != "" && !slices.Contains(VersionGroupRegions[group], detail.Region) {
			continue
		}

		specific := 0
		if detail.Region != "" || (checkForm && !isDefault && detail.RequiredForm == form) {
			specific = 1
		}
		own := 0
		if detail.VersionGroup == group {
			own = 1
		}
		key := [3]int{specific, own, detailGeneration}
		if best == -1 || compareKeys(key, bestKey) > 0 {
			best, bestKey = i, key
		}
	}
	if best == -1 {
		return EvolutionDetail{}, false
	}

	return details[best], true
}

func compareKeys(a, b [3]int) int {
	for i := range a {
		if a[i] != b[i] {
			return a[i] - b[i]
		}
	}

	return 0
}

// Hint is the short text for how a detail triggers, such as "Level 16",
// "Water Stone", "Trade holding Metal Coat" or "Friendship, day". It is ""
// when the detail has a condition the text doesn't cover (spec 09, detail 16).
func Hint(detail EvolutionDetail) string {
	if detail.Unsupported {
		return ""
	}

	var parts []string
	switch detail.Trigger {
	case "level-up":
		if detail.MinLevel > 0 {
			parts = append(parts, "Level "+strconv.Itoa(detail.MinLevel))
		}
		if detail.MinHappiness > 0 {
			parts = append(parts, "Friendship")
		}
		if len(parts) == 0 {
			parts = append(parts, "Level up")
		}
		if detail.HeldItem != "" {
			parts = append(parts, "holding "+TitleSlug(detail.HeldItem))
		}
	case "use-item":
		if detail.Item == "" {
			return ""
		}
		parts = append(parts, TitleSlug(detail.Item))
	case "trade":
		trade := "Trade"
		if detail.HeldItem != "" {
			trade += " holding " + TitleSlug(detail.HeldItem)
		}
		parts = append(parts, trade)
	default:
		return ""
	}

	if detail.TimeOfDay != "" {
		parts = append(parts, detail.TimeOfDay)
	}
	if detail.KnownMove != "" {
		parts = append(parts, "knowing "+TitleSlug(detail.KnownMove))
	}
	if detail.Location != "" {
		parts = append(parts, "at "+TitleSlug(detail.Location))
	}

	return strings.Join(parts, ", ")
}

// TitleSlug formats a PokeAPI slug for display: hyphens become spaces and
// each word is capitalized (water-stone → Water Stone).
func TitleSlug(slug string) string {
	words := strings.Fields(strings.ReplaceAll(slug, "-", " "))
	for i, word := range words {
		words[i] = Capitalize(word)
	}

	return strings.Join(words, " ")
}

// Family returns the Pokemon's whole evolution family in version for Lookup,
// earliest stage first (spec 09, decision 9). It returns nil when the
// Pokemon's own species isn't in that game's generation.
func Family(ctx context.Context, baseURL string, pokemon Pokemon, version string) ([]FamilyStage, error) {
	if pokemon.Species == "" {
		return nil, nil
	}

	species, err := SpeciesCached(ctx, baseURL, pokemon.Species)
	if err != nil {
		return nil, err
	}
	generation := VersionGeneration(version)
	if generation == 0 || species.Generation == 0 || species.Generation > generation {
		return nil, nil
	}
	current := strings.ToLower(pokemon.Name)
	if species.ChainID == "" {
		return []FamilyStage{{Name: current, Current: true}}, nil
	}

	chain, err := ChainCached(ctx, baseURL, species.ChainID)
	if err != nil {
		return nil, err
	}
	all := map[string]Species{}
	if err := loadChainSpecies(ctx, baseURL, chain, all); err != nil {
		return nil, err
	}

	return BuildFamily(chain, all, species.Name, current, version), nil
}

func loadChainSpecies(ctx context.Context, baseURL string, link ChainLink, all map[string]Species) error {
	species, err := SpeciesCached(ctx, baseURL, link.Species)
	if err != nil {
		return err
	}
	all[link.Species] = species
	for _, next := range link.EvolvesTo {
		if err := loadChainSpecies(ctx, baseURL, next, all); err != nil {
			return err
		}
	}

	return nil
}

// BuildFamily lists a chain's stages breadth-first, keeping stages whose
// species is in the game's generation. A stage whose previous stage was
// left out (Pichu in Red) starts the list without a From. Pure for testing.
func BuildFamily(chain ChainLink, species map[string]Species, currentSpecies, currentForm, version string) []FamilyStage {
	generation := VersionGeneration(version)

	type queued struct {
		link ChainLink
		from string // shown previous stage's slug, "" if none
	}

	var stages []FamilyStage
	queue := []queued{{link: chain}}
	for len(queue) > 0 {
		item := queue[0]
		queue = queue[1:]

		stageSpecies := species[item.link.Species]
		shown := stageSpecies.Generation != 0 && stageSpecies.Generation <= generation
		from := ""
		hint := ""
		if shown && item.from != "" {
			fromDefault := strings.ToLower(item.from)
			if detail, ok := chooseDetail(item.link.Details, fromDefault, true, version, false); ok {
				from = item.from
				hint = Hint(detail)
			} else {
				shown = false
			}
		}

		name := stageSpecies.DefaultVariety()
		if item.link.Species == currentSpecies {
			name = currentForm
		}
		next := ""
		if shown {
			stages = append(stages, FamilyStage{
				Name:    name,
				From:    from,
				Hint:    hint,
				Current: item.link.Species == currentSpecies,
			})
			next = stageSpecies.DefaultVariety()
		}
		for _, child := range item.link.EvolvesTo {
			queue = append(queue, queued{link: child, from: next})
		}
	}

	return stages
}
