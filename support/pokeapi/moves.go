package pokeapi

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strings"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
)

// BDSPVersionGroup is the PokeAPI version group of Brilliant Diamond and
// Shining Pearl, the one game with damage rules in v1 (spec 10, decision 15).
const BDSPVersionGroup = "brilliant-diamond-shining-pearl"

// damageVersionGroups are the version groups Battle Companion has damage
// rules for. Later generations get their own specs (spec 10, decision 16).
var damageVersionGroups = map[string]bool{BDSPVersionGroup: true}

// DamageModeled reports whether a game version has damage rules. Other games
// get Lookup's type-only pick (spec 10, decision 17).
func DamageModeled(version string) bool {
	return damageVersionGroups[VersionGroups[version]]
}

// LearnedMove is one way a Pokemon learns a move in a version group.
type LearnedMove struct {
	Move   string
	Method string
	Level  int
	// Order sorts moves learned at the same level; 0 when PokeAPI has none.
	Order int
}

// Learnable returns every move slug in the learnset, by any method, sorted
// and without repeats (spec 10, detail 19).
func Learnable(learnset []LearnedMove) []string {
	var moves []string
	for _, learned := range learnset {
		if !slices.Contains(moves, learned.Move) {
			moves = append(moves, learned.Move)
		}
	}
	sort.Strings(moves)

	return moves
}

// InferMoves builds an opponent's moveset the way the games build wild and
// most trainer movesets: walk the level-up moves in order up to its level,
// skip moves it already knows, and keep the last 4 (spec 10, decision 7).
func InferMoves(learnset []LearnedMove, level int) []string {
	var levelUp []LearnedMove
	for _, learned := range learnset {
		if learned.Method == "level-up" && learned.Level <= level {
			levelUp = append(levelUp, learned)
		}
	}
	sort.SliceStable(levelUp, func(i, j int) bool {
		if levelUp[i].Level != levelUp[j].Level {
			return levelUp[i].Level < levelUp[j].Level
		}

		return levelUp[i].Order < levelUp[j].Order
	})

	var known []string
	for _, learned := range levelUp {
		if slices.Contains(known, learned.Move) {
			continue
		}
		known = append(known, learned.Move)
		if len(known) > 4 {
			known = known[1:]
		}
	}

	return known
}

// MoveData is the subset of GET /move/{name} Battle Companion uses, with the
// values that applied before later changes.
type MoveData struct {
	Name        string
	Power       int // 0 when PokeAPI's power is null
	Type        string
	DamageClass string
	MinHits     int    // 0 unless it is a multi-hit move
	Category    string // PokeAPI meta category, such as "damage" or "ohko"
	Past        []PastMoveValues
}

// PastMoveValues are the values a move had before VersionGroup changed them;
// a zero Power or empty Type means that value didn't change there.
type PastMoveValues struct {
	VersionGroup string
	Power        int
	Type         string
}

// Move is a move as it works in one version group.
type Move struct {
	Name        string
	Power       int
	Type        string
	DamageClass string
	MinHits     int
	Category    string
}

// In resolves the move for a version group: for each value, the earliest
// past entry from a later version group holds the value that applied then
// (spec 10, detail 21).
func (m MoveData) In(versionGroup string) Move {
	move := Move{
		Name:        m.Name,
		Power:       m.Power,
		Type:        m.Type,
		DamageClass: m.DamageClass,
		MinHits:     m.MinHits,
		Category:    m.Category,
	}

	past := slices.Clone(m.Past)
	sort.SliceStable(past, func(i, j int) bool {
		return versionGroupIndex(past[i].VersionGroup) < versionGroupIndex(past[j].VersionGroup)
	})
	at := versionGroupIndex(versionGroup)
	powerSet, typeSet := false, false
	for _, values := range past {
		if versionGroupIndex(values.VersionGroup) <= at {
			continue
		}
		if values.Power != 0 && !powerSet {
			move.Power, powerSet = values.Power, true
		}
		if values.Type != "" && !typeSet {
			move.Type, typeSet = values.Type, true
		}
	}

	return move
}

// versionGroupOrder lists PokeAPI's version groups in release order (static
// snapshot of /version-group, 2026-12-31). A version group missing from it is
// newer than all of them.
var versionGroupOrder = []string{
	"red-green-japan", "blue-japan", "red-blue", "yellow",
	"gold-silver", "crystal",
	"ruby-sapphire", "emerald", "colosseum", "firered-leafgreen", "xd",
	"diamond-pearl", "platinum", "heartgold-soulsilver",
	"black-white", "black-2-white-2",
	"x-y", "omega-ruby-alpha-sapphire",
	"sun-moon", "ultra-sun-ultra-moon", "lets-go-pikachu-lets-go-eevee",
	"sword-shield", "the-isle-of-armor", "the-crown-tundra", "brilliant-diamond-shining-pearl", "legends-arceus",
	"scarlet-violet", "the-teal-mask", "the-indigo-disk", "legends-za", "mega-dimension", "champions",
}

func versionGroupIndex(group string) int {
	if i := slices.Index(versionGroupOrder, group); i >= 0 {
		return i
	}

	return len(versionGroupOrder)
}

type movePayload struct {
	Name        string   `json:"name"`
	Power       *int     `json:"power"`
	Type        namedRef `json:"type"`
	DamageClass namedRef `json:"damage_class"`
	Meta        *struct {
		MinHits  *int     `json:"min_hits"`
		Category namedRef `json:"category"`
	} `json:"meta"`
	PastValues []struct {
		Power        *int      `json:"power"`
		Type         *namedRef `json:"type"`
		VersionGroup namedRef  `json:"version_group"`
	} `json:"past_values"`
}

// MoveCached fetches a move through the cache, so every team member and
// opponent sharing a move reuses one payload (spec 10, detail 21).
func MoveCached(ctx context.Context, baseURL, name string) (MoveData, error) {
	query := strings.ToLower(strings.TrimSpace(name))

	return cache.Remember(ctx, "pokeapi:move:v1:"+query, cacheTTL,
		func(ctx context.Context) (MoveData, error) {
			return fetchMove(ctx, baseURL, query)
		})
}

func fetchMove(ctx context.Context, baseURL, name string) (MoveData, error) {
	if name == "" {
		return MoveData{}, ErrNotFound
	}

	res, err := httpclient.Get(ctx, baseURL+"/move/"+url.PathEscape(name))
	if err != nil {
		return MoveData{}, fmt.Errorf("pokeapi move %s: %w", name, err)
	}
	if res.Status == 404 {
		return MoveData{}, fmt.Errorf("pokeapi move %s: %w", name, ErrNotFound)
	}
	if res.Status == 429 {
		return MoveData{}, fmt.Errorf("pokeapi move %s: status %d: %w", name, res.Status, ErrRateLimited)
	}
	if res.Status < 200 || res.Status > 299 {
		return MoveData{}, fmt.Errorf("pokeapi move %s: status %d", name, res.Status)
	}

	payload, err := res.JSON[movePayload]()
	if err != nil {
		return MoveData{}, fmt.Errorf("pokeapi move %s: %w", name, err)
	}

	move := MoveData{
		Name:        payload.Name,
		Type:        payload.Type.Name,
		DamageClass: payload.DamageClass.Name,
	}
	if payload.Power != nil {
		move.Power = *payload.Power
	}
	if payload.Meta != nil {
		if payload.Meta.MinHits != nil {
			move.MinHits = *payload.Meta.MinHits
		}
		move.Category = payload.Meta.Category.Name
	}
	for _, past := range payload.PastValues {
		values := PastMoveValues{VersionGroup: past.VersionGroup.Name}
		if past.Power != nil {
			values.Power = *past.Power
		}
		if past.Type != nil {
			values.Type = past.Type.Name
		}
		move.Past = append(move.Past, values)
	}

	return move, nil
}

// LoadMoves fetches moves through the cache and resolves each for the version
// group.
func LoadMoves(ctx context.Context, baseURL, versionGroup string, names []string) ([]Move, error) {
	moves := make([]Move, 0, len(names))
	for _, name := range names {
		data, err := MoveCached(ctx, baseURL, name)
		if err != nil {
			return nil, err
		}
		moves = append(moves, data.In(versionGroup))
	}

	return moves, nil
}

// LoadTypeChart adds each type's raw damage relations to the chart, through
// the same cache Lookup uses.
func LoadTypeChart(ctx context.Context, baseURL string, chart TypeChart, types []string) error {
	for _, name := range TypeNames(types) {
		if _, ok := chart[name]; ok {
			continue
		}
		relations, err := typeDamageCached(ctx, baseURL, name)
		if err != nil {
			return err
		}
		chart[name] = relations
	}

	return nil
}
