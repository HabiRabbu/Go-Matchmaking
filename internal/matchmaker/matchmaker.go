package matchmaker

import (
	"context"
	"math"
	"math/rand"
	"os"
	"strconv"
	"time"

	"github.com/HabiRabbu/go-matchmaking/internal/model"
	"github.com/HabiRabbu/go-matchmaking/internal/store"
	"github.com/HabiRabbu/go-matchmaking/internal/utils"
)

const maxWait = 90 * time.Second

func MmrTolerance(wait time.Duration) int {
	base, max := 50.0, 500.0
	x := base + (max-base)*math.Min(wait.Seconds()/60.0, 1.0)
	return int(x)
}

type Matchmaker struct {
	Store *store.Memory
}

func New(Store *store.Memory) *Matchmaker {
	return &Matchmaker{Store: Store}
}

func (m *Matchmaker) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	start := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.tick(time.Since(start))
		}
	}
}

func (m *Matchmaker) tick(_ time.Duration) {
	q := m.Store.SnapshotQueue()
	if len(q) < 2 {
		return
	}

	used := map[string]bool{}
	perm := rand.Perm(len(q))

	for _, ii := range perm {
		i := ii
		if used[q[i].ID] {
			continue
		}

		bestJ, bestDiff := -1, math.MaxInt
		tolI := MmrTolerance(time.Since(q[i].JoinedAt))

		// normal search
		for j := 0; j < len(q); j++ {
			if j == i || used[q[j].ID] {
				continue
			}
			if q[i].PingMS > 120 || q[j].PingMS > 120 {
				continue
			}

			tolJ := MmrTolerance(time.Since(q[j].JoinedAt))
			tol := max(tolI, tolJ)
			diff := utils.Abs(q[i].MMR - q[j].MMR)
			if diff <= tol && diff < bestDiff {
				bestDiff, bestJ = diff, j
			}
		}

		// if not found, fallback - pick closest by MMR
		if bestJ == -1 && time.Since(q[i].JoinedAt) > maxWait {
			closestJ, closest := -1, math.MaxInt
			for j := 0; j < len(q); j++ {
				if j == i || used[q[j].ID] {
					continue
				}
				if q[i].PingMS > 120 || q[j].PingMS > 120 {
					continue
				}
				d := utils.Abs(q[i].MMR - q[j].MMR)
				if d < closest {
					closest, closestJ = d, j
				}
			}
			bestJ = closestJ
		}

		// if found, create match
		if bestJ != -1 {
			m.Store.RemoveFromQueue(q[i].ID)
			m.Store.RemoveFromQueue(q[bestJ].ID)
			mt := m.Store.CreateMatch([]string{q[i].ID, q[bestJ].ID})
			go m.simulateMatch(mt)
			used[q[i].ID], used[q[bestJ].ID] = true, true
		}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func simDuration() time.Duration {
	if v := os.Getenv("SIM_MS"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil && ms > 0 {
			return time.Duration(ms) * time.Millisecond
		}
	}
	return time.Duration(2000+rand.Intn(1000)) * time.Millisecond
}

func (m *Matchmaker) simulateMatch(mt *model.Match) {
	// pretending a race happens
	time.Sleep(simDuration())

	winner, loser := mt.Players[0], mt.Players[1]
	pick := rand.Float64()
	if pick < 0.55 { // simple for now(?)
		winner, loser = mt.Players[0], mt.Players[1]
	} else {
		winner, loser = mt.Players[1], mt.Players[0]
	}

	// Elo update: +20 / -20 MVP
	m.Store.UpdateElo(winner, +20)
	m.Store.IncWin(winner)
	m.Store.UpdateElo(loser, -20)
	m.Store.IncLoss(loser)

	m.Store.DeleteMatch(mt.ID)
}
