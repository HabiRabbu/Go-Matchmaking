package httpapi

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/HabiRabbu/go-matchmaking/internal/model"
)

func (h *Handler) seedStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	h.seederMu.Lock()
	running := (h.seederCancel != nil)
	h.seederMu.Unlock()
	respond(w, 200, map[string]any{"running": running})
}

func (h *Handler) seedPlayers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var in model.SeedIn
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		respond(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if in.Count <= 0 {
		in.Count = 50
	}
	if in.MMRMin == 0 && in.MMRMax == 0 {
		in.MMRMin, in.MMRMax = 900, 1300
	}
	if in.PingMin == 0 && in.PingMax == 0 {
		in.PingMin, in.PingMax = 20, 90
	}
	if len(in.Platforms) == 0 {
		in.Platforms = []string{"pc"}
	}

	for i := 0; i < in.Count; i++ {
		mmr := in.MMRMin + rand.Intn(max(1, in.MMRMax-in.MMRMin+1))
		ping := in.PingMin + rand.Intn(max(1, in.PingMax-in.PingMin+1))
		plat := in.Platforms[rand.Intn(len(in.Platforms))]
		p := &model.Player{MMR: mmr, PingMS: ping, Platform: plat}
		h.Store.Enqueue(p)
	}
	respond(w, 200, map[string]any{"seeded": in.Count})
}

func (h *Handler) seedStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var in model.SeedToggleIn
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		respond(w, 400, map[string]string{"error": err.Error()})
		return
	}

	if in.IntervalMS <= 0 {
		in.IntervalMS = 5000
	}
	if in.Batch <= 0 {
		in.Batch = 1
	}
	if in.MMRMin == 0 && in.MMRMax == 0 {
		in.MMRMin, in.MMRMax = 900, 1300
	}
	if in.PingMin == 0 && in.PingMax == 0 {
		in.PingMin, in.PingMax = 20, 90
	}
	if len(in.Platforms) == 0 {
		in.Platforms = []string{"pc"}
	}

	if !in.UseExisting && !in.CreateNew {
		respond(w, 400, map[string]string{"error": "set use_existing or create_new"})
		return
	}

	h.seederMu.Lock()
	defer h.seederMu.Unlock()

	if h.seederCancel != nil {
		h.seederCancel()
		h.seederCancel = nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	h.seederCancel = cancel
	go h.runSeeder(ctx, in)

	respond(w, 200, map[string]any{
		"running":     true,
		"interval_ms": in.IntervalMS,
		"batch":       in.Batch,
	})
}

func (h *Handler) seedStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	h.seederMu.Lock()
	defer h.seederMu.Unlock()
	if h.seederCancel != nil {
		h.seederCancel()
		h.seederCancel = nil
		respond(w, 200, map[string]any{"stopped": true})
		return
	}
	respond(w, 200, map[string]any{"stopped": false, "message": "no seeder running"})
}

func (h *Handler) runSeeder(ctx context.Context, cfg model.SeedToggleIn) {
	t := time.NewTicker(time.Duration(cfg.IntervalMS) * time.Millisecond)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			for k := 0; k < cfg.Batch; k++ {
				h.enqueueOneRandom(cfg)
			}
		}
	}
}

func (h *Handler) enqueueOneRandom(cfg model.SeedToggleIn) {
	if cfg.UseExisting {
		players := h.Store.ListPlayers()
		if len(players) > 0 {
			for _, idx := range rand.Perm(len(players)) {
				p := players[idx]
				if !h.Store.IsQueued(p.ID) {
					ping := clamp(cfg.PingMin+rand.Intn(max(1, cfg.PingMax-cfg.PingMin+1)), 5, 90)
					h.Store.Enqueue(&model.Player{
						ID:       p.ID,
						MMR:      p.MMR,
						PingMS:   ping,
						Platform: p.Platform,
					})
					return
				}
			}
		}
	}

	if cfg.CreateNew {
		mmr := cfg.MMRMin + rand.Intn(max(1, cfg.MMRMax-cfg.MMRMin+1))
		ping := clamp(cfg.PingMin+rand.Intn(max(1, cfg.PingMax-cfg.PingMin+1)), 5, 90)
		plat := cfg.Platforms[rand.Intn(len(cfg.Platforms))]
		h.Store.Enqueue(&model.Player{MMR: mmr, PingMS: ping, Platform: plat})
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
