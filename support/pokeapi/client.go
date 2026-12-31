package pokeapi

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
)

// ErrNotFound reports an unknown Pokemon name, matching the old app's
// "Pokemon not found" behavior.
var ErrNotFound = errors.New("pokemon not found")

// ErrRateLimited reports that PokeAPI answered 429, so the caller should tell
// the user to retry later instead of surfacing an error page.
var ErrRateLimited = errors.New("pokeapi rate limited")

// cacheTTL keeps PokeAPI pokemon and shared type payloads for a day. Failed
// lookups are not cached because cache.Remember skips failed computations.
const cacheTTL = 24 * time.Hour

// BaseURL returns the PokeAPI root, overridable per environment (for example
// to point staging or tests at a mock API).
func BaseURL() string {
	if base := strings.TrimSpace(os.Getenv("POKE_API_BASE_URL")); base != "" {
		return strings.TrimSuffix(base, "/")
	}

	return DefaultBaseURL
}

// Pokemon is the subset of GET /pokemon/{name} the app uses.
type Pokemon struct {
	Name    string
	Types   []string
	Sprites string
	// Species and IsDefault place the Pokemon in its evolution chain: the
	// species slug, and whether this is the species' default form (spec 09).
	Species   string
	IsDefault bool
	// Stats are the base stats, and Learnsets the moves it learns in each
	// version group that has damage rules, by any method (spec 10, detail 21).
	Stats     BaseStats
	Learnsets map[string][]LearnedMove
}

type pokemonPayload struct {
	Name      string   `json:"name"`
	IsDefault bool     `json:"is_default"`
	Species   namedRef `json:"species"`
	Types     []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
	Sprites struct {
		FrontDefault *string `json:"front_default"`
	} `json:"sprites"`
	Stats []struct {
		BaseStat int      `json:"base_stat"`
		Stat     namedRef `json:"stat"`
	} `json:"stats"`
	Moves []struct {
		Move                namedRef `json:"move"`
		VersionGroupDetails []struct {
			LevelLearnedAt  int      `json:"level_learned_at"`
			MoveLearnMethod namedRef `json:"move_learn_method"`
			Order           *int     `json:"order"`
			VersionGroup    namedRef `json:"version_group"`
		} `json:"version_group_details"`
	} `json:"moves"`
}

type typePayload struct {
	DamageRelations struct {
		DoubleDamageFrom []namedRef `json:"double_damage_from"`
		HalfDamageFrom   []namedRef `json:"half_damage_from"`
		NoDamageFrom     []namedRef `json:"no_damage_from"`
	} `json:"damage_relations"`
}

type namedRef struct {
	Name string `json:"name"`
}

type cachedLookup struct {
	Pokemon Pokemon
	Damage  DamageRelations
}

// pokemonCacheKey is versioned: v2 added Species and IsDefault (spec 09), and
// v3 added Stats and Learnsets (spec 10), so entries cached before that are
// never read back without them.
const pokemonCacheKey = "pokeapi:pokemon:v3:"

// LookupCached fetches a Pokemon through the cache so repeat views and
// recommendations don't refetch PokeAPI.
func LookupCached(ctx context.Context, baseURL, name string) (Pokemon, DamageRelations, error) {
	query := strings.ToLower(strings.TrimSpace(name))

	cached, err := cache.Remember(ctx, pokemonCacheKey+query, cacheTTL,
		func(ctx context.Context) (cachedLookup, error) {
			pokemon, damage, err := Lookup(ctx, baseURL, query)
			if err != nil {
				return cachedLookup{}, err
			}

			return cachedLookup{Pokemon: pokemon, Damage: damage}, nil
		})
	if err != nil {
		return Pokemon{}, DamageRelations{}, err
	}

	return cached.Pokemon, cached.Damage, nil
}

// Lookup fetches a Pokemon by name with its merged damage relations.
func Lookup(ctx context.Context, baseURL, name string) (Pokemon, DamageRelations, error) {
	query := strings.ToLower(strings.TrimSpace(name))
	if query == "" {
		return Pokemon{}, DamageRelations{}, ErrNotFound
	}

	res, err := httpclient.Get(ctx, baseURL+"/pokemon/"+url.PathEscape(query))
	if err != nil {
		return Pokemon{}, DamageRelations{}, fmt.Errorf("pokeapi pokemon %s: %w", query, err)
	}

	if res.Status == 404 {
		return Pokemon{}, DamageRelations{}, ErrNotFound
	}
	if res.Status == 429 {
		return Pokemon{}, DamageRelations{}, fmt.Errorf("pokeapi pokemon %s: status %d: %w", query, res.Status, ErrRateLimited)
	}
	if res.Status < 200 || res.Status > 299 {
		return Pokemon{}, DamageRelations{}, fmt.Errorf("pokeapi pokemon %s: status %d", query, res.Status)
	}

	payload, err := res.JSON[pokemonPayload]()
	if err != nil {
		return Pokemon{}, DamageRelations{}, fmt.Errorf("pokeapi pokemon %s: %w", query, err)
	}

	types := make([]string, 0, len(payload.Types))
	for _, t := range payload.Types {
		types = append(types, Capitalize(t.Type.Name))
	}

	var sprites string
	if payload.Sprites.FrontDefault != nil {
		sprites = *payload.Sprites.FrontDefault
	}

	damage, err := damageForTypes(ctx, baseURL, TypeNames(types))
	if err != nil {
		return Pokemon{}, DamageRelations{}, err
	}

	return Pokemon{
		Name:      Capitalize(payload.Name),
		Types:     types,
		Sprites:   sprites,
		Species:   payload.Species.Name,
		IsDefault: payload.IsDefault,
		Stats:     baseStats(payload),
		Learnsets: learnsets(payload),
	}, damage, nil
}

func baseStats(payload pokemonPayload) BaseStats {
	var stats BaseStats
	for _, stat := range payload.Stats {
		switch stat.Stat.Name {
		case "hp":
			stats.HP = stat.BaseStat
		case "attack":
			stats.Attack = stat.BaseStat
		case "defense":
			stats.Defense = stat.BaseStat
		case "special-attack":
			stats.SpAttack = stat.BaseStat
		case "special-defense":
			stats.SpDefense = stat.BaseStat
		case "speed":
			stats.Speed = stat.BaseStat
		}
	}

	return stats
}

// learnsets keeps only the version groups with damage rules, so the cached
// entry stays small.
func learnsets(payload pokemonPayload) map[string][]LearnedMove {
	out := map[string][]LearnedMove{}
	for _, move := range payload.Moves {
		for _, detail := range move.VersionGroupDetails {
			group := detail.VersionGroup.Name
			if !damageVersionGroups[group] {
				continue
			}
			order := 0
			if detail.Order != nil {
				order = *detail.Order
			}
			out[group] = append(out[group], LearnedMove{
				Move:   move.Move.Name,
				Method: detail.MoveLearnMethod.Name,
				Level:  detail.LevelLearnedAt,
				Order:  order,
			})
		}
	}

	return out
}

func damageForTypes(ctx context.Context, baseURL string, types []string) (DamageRelations, error) {
	all := make([]DamageRelations, 0, len(types))

	for _, name := range types {
		damage, err := typeDamageCached(ctx, baseURL, name)
		if err != nil {
			return DamageRelations{}, err
		}
		all = append(all, damage)
	}

	return MergeDamageRelations(all), nil
}

// typeDamageCached caches each type's raw damage relations separately so every
// Pokemon sharing a type reuses one fetched payload.
func typeDamageCached(ctx context.Context, baseURL, name string) (DamageRelations, error) {
	query := strings.ToLower(strings.TrimSpace(name))

	return cache.Remember(ctx, "pokeapi:type:"+query, cacheTTL,
		func(ctx context.Context) (DamageRelations, error) {
			return fetchTypeDamage(ctx, baseURL, query)
		})
}

func fetchTypeDamage(ctx context.Context, baseURL, name string) (DamageRelations, error) {
	res, err := httpclient.Get(ctx, baseURL+"/type/"+url.PathEscape(name))
	if err != nil {
		return DamageRelations{}, fmt.Errorf("pokeapi type %s: %w", name, err)
	}
	if res.Status == 429 {
		return DamageRelations{}, fmt.Errorf("pokeapi type %s: status %d: %w", name, res.Status, ErrRateLimited)
	}
	if res.Status < 200 || res.Status > 299 {
		return DamageRelations{}, fmt.Errorf("pokeapi type %s: status %d", name, res.Status)
	}

	payload, err := res.JSON[typePayload]()
	if err != nil {
		return DamageRelations{}, fmt.Errorf("pokeapi type %s: %w", name, err)
	}

	return DamageRelations{
		DoubleDamageFrom: names(payload.DamageRelations.DoubleDamageFrom),
		HalfDamageFrom:   names(payload.DamageRelations.HalfDamageFrom),
		NoDamageFrom:     names(payload.DamageRelations.NoDamageFrom),
	}, nil
}

func names(refs []namedRef) []string {
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		out = append(out, ref.Name)
	}

	return out
}
