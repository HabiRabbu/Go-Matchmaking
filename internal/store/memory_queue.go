package store

import (
	"time"

	"github.com/HabiRabbu/go-matchmaking/internal/model"
)

// Queue
func (m *Memory) Enqueue(p *model.Player) string {
	m.mu.Lock()
	defer m.mu.Unlock()

	if p.ID == "" {
		p.ID = m.genID("p")
	}
	if _, exists := m.queueIndex[p.ID]; exists {
		return p.ID
	}

	p.JoinedAt = time.Now().UTC()
	m.queue = append(m.queue, p)
	m.queueIndex[p.ID] = len(m.queue) - 1
	m.players[p.ID] = p
	if _, ok := m.leaderboard[p.ID]; !ok {
		m.leaderboard[p.ID] = &model.EloEntry{PlayerID: p.ID, Elo: p.MMR}
	}
	return p.ID
}

func (m *Memory) QueueLen() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.queue)
}

func (m *Memory) ListQueueIDs() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, len(m.queue))
	for i, p := range m.queue {
		ids[i] = p.ID
	}
	return ids
}

func (m *Memory) SnapshotQueueDetailed() []struct {
	ID     string
	MMR    int
	Joined time.Time
	Ping   int
} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]struct {
		ID     string
		MMR    int
		Joined time.Time
		Ping   int
	}, len(m.queue))
	for i, p := range m.queue {
		out[i] = struct {
			ID     string
			MMR    int
			Joined time.Time
			Ping   int
		}{ID: p.ID, MMR: p.MMR, Joined: p.JoinedAt, Ping: p.PingMS}
	}
	return out
}

func (m *Memory) SnapshotQueue() []*model.Player {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*model.Player, len(m.queue))
	copy(out, m.queue)
	return out
}

func (m *Memory) RemoveFromQueue(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	idx, ok := m.queueIndex[id]
	if !ok {
		return false
	}
	lastIdx := len(m.queue) - 1
	m.queue[idx], m.queue[lastIdx] = m.queue[lastIdx], m.queue[idx]
	moved := m.queue[idx]
	m.queue = m.queue[:lastIdx]
	delete(m.queueIndex, id)
	if idx < len(m.queue) {
		m.queueIndex[moved.ID] = idx
	}
	return true
}
