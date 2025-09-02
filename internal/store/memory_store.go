package store

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/HabiRabbu/go-matchmaking/internal/model"
)

type Memory struct {
	mu sync.RWMutex

	queue      []*model.Player
	queueIndex map[string]int

	players     map[string]*model.Player
	matches     map[string]*model.Match
	leaderboard map[string]*model.EloEntry
}

func NewMemory() *Memory {
	return &Memory{
		queueIndex:  make(map[string]int),
		players:     make(map[string]*model.Player),
		matches:     make(map[string]*model.Match),
		leaderboard: make(map[string]*model.EloEntry),
	}
}

func (m *Memory) genID(prefix string) string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return prefix + "-" + time.Now().UTC().Format("20060102T150405.000000000")
	}
	return prefix + "-" + hex.EncodeToString(b)
}

func (m *Memory) ListPlayers() []*model.Player {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*model.Player, 0, len(m.players))
	for _, p := range m.players {
		out = append(out, p)
	}
	return out
}

func (m *Memory) IsQueued(id string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.queueIndex[id]
	return ok
}
