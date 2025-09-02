package store

import (
	"sort"
	"time"

	"github.com/HabiRabbu/go-matchmaking/internal/model"
)

// Matches
func (m *Memory) CreateMatch(playerIDs []string) *model.Match {
	m.mu.Lock()
	defer m.mu.Unlock()
	mt := &model.Match{
		ID:        m.genID("m"),
		Players:   append([]string(nil), playerIDs...),
		CreatedAt: time.Now().UTC(),
	}
	m.matches[mt.ID] = mt
	return mt
}

func (m *Memory) GetMatches() []*model.Match {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]*model.Match, 0, len(m.matches))
	for _, v := range m.matches {
		res = append(res, v)
	}

	sort.Slice(res, func(i, j int) bool {
		if !res[i].CreatedAt.Equal(res[j].CreatedAt) {
			return res[i].CreatedAt.Before(res[j].CreatedAt)
		}
		return res[i].ID < res[j].ID
	})

	return res
}

func (m *Memory) DeleteMatch(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.matches, id)
}
