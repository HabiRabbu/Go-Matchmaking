package model

import "time"

type Player struct {
	ID       string    `json:"id"`
	MMR      int       `json:"mmr"`
	PingMS   int       `json:"ping_ms"`
	Platform string    `json:"platform"`
	JoinedAt time.Time `json:"joined_at"`
}

type Match struct {
	ID        string    `json:"id"`
	Players   []string  `json:"players"`
	CreatedAt time.Time `json:"created_at"`
}

type Placement struct {
	PlayerID string `json:"player_id"`
	Position int    `json:"position"`
}

//Leaderboards

type LeaderboardResponse struct {
	Total   int        `json:"total"`
	Entries []EloEntry `json:"entries"`
}

type EloEntry struct {
	PlayerID string `json:"player_id"`
	Elo      int    `json:"elo"`
	Wins     int    `json:"wins"`
	Losses   int    `json:"losses"`
}
