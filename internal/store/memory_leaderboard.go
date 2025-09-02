package store

import (
	"sort"

	"github.com/HabiRabbu/go-matchmaking/internal/model"
)

// Leaderboard helpers

func (m *Memory) IsInLeaderboard(id string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e := m.leaderboard[id]

	return e != nil
}

func (m *Memory) UpdateElo(id string, delta int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.leaderboard[id]
	if e == nil {
		e = &model.EloEntry{PlayerID: id, Elo: 1200}
		m.leaderboard[id] = e
	}
	e.Elo += delta
	if e.Elo < 0 {
		e.Elo = 0
	}
}

func (m *Memory) IncWin(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.leaderboard[id]
	if e == nil {
		e = &model.EloEntry{PlayerID: id, Elo: 1200}
		m.leaderboard[id] = e
	}
	e.Wins++
}

func (m *Memory) IncLoss(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.leaderboard[id]
	if e == nil {
		e = &model.EloEntry{PlayerID: id, Elo: 1200}
		m.leaderboard[id] = e
	}
	e.Losses++
}

func (m *Memory) GetLeaderboard(limit int) ([]model.EloEntry, int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	arr := make([]model.EloEntry, 0, len(m.leaderboard))
	for _, e := range m.leaderboard {
		arr = append(arr, *e)
	}

	sort.Slice(arr, func(i, j int) bool {
		if arr[i].Elo != arr[j].Elo {
			return arr[i].Elo > arr[j].Elo
		}
		if arr[i].Wins != arr[j].Wins {
			return arr[i].Wins > arr[j].Wins
		}
		if arr[i].Losses != arr[j].Losses {
			return arr[i].Losses < arr[j].Losses
		}
		return arr[i].PlayerID < arr[j].PlayerID
	})
	if limit > 0 && limit < len(arr) {
		arr = arr[:limit]
	}
	return arr, len(arr)
}
