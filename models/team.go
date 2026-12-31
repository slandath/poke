package models

import (
	"time"
)

// Team statuses: one active roster per (user, version), unlimited enshrined
// memorials.
const (
	TeamActive    = "active"
	TeamEnshrined = "enshrined"
)

// Team is a 6-Pokemon roster for one game version.
type Team struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Version     string     `json:"version"`
	Status      string     `json:"status"`
	EnshrinedAt *time.Time `json:"enshrined_at"`
	Title       *string    `json:"title"`
	Notes       *string    `json:"notes"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User    *User         `json:"user,omitzero" model:"belongs_to"`
	Pokemon []TeamPokemon `json:"pokemon,omitzero" model:"has_many"`
}

// TeamPokemon is one member of a team, stored by name; details come from
// PokeAPI at read time. Level, Nature and Move1–Move4 are its battle data for
// Battle Companion (spec 10, detail 20), all optional. Moves are PokeAPI move
// slugs and natures are lowercase nature names.
type TeamPokemon struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	Name      string    `json:"name"`
	Level     *int      `json:"level"`
	Nature    *string   `json:"nature"`
	Move1     *string   `json:"move1"`
	Move2     *string   `json:"move2"`
	Move3     *string   `json:"move3"`
	Move4     *string   `json:"move4"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
}

func (Team) TableName() string {
	return "teams"
}

func (TeamPokemon) TableName() string {
	return "team_pokemon"
}

// Moves returns the member's stored moves in slot order, skipping empty
// slots.
func (p TeamPokemon) Moves() []string {
	var moves []string
	for _, move := range []*string{p.Move1, p.Move2, p.Move3, p.Move4} {
		if move != nil && *move != "" {
			moves = append(moves, *move)
		}
	}

	return moves
}

// HasBattleData reports whether Battle Companion considers the member: it
// needs a level and at least one move (spec 10, decision 6).
func (p TeamPokemon) HasBattleData() bool {
	return p.Level != nil && len(p.Moves()) > 0
}
