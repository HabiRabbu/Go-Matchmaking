package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/HabiRabbu/go-matchmaking/internal/matchmaker"
	"github.com/HabiRabbu/go-matchmaking/internal/model"
	"github.com/HabiRabbu/go-matchmaking/internal/store"
	"github.com/HabiRabbu/go-matchmaking/internal/utils"
)

type Handler struct {
	Store *store.Memory
	MM    *matchmaker.Matchmaker

	seederMu     sync.Mutex
	seederCancel context.CancelFunc
}

func NewHandler(s *store.Memory, mm *matchmaker.Matchmaker) *Handler {
	return &Handler{Store: s, MM: mm}
}

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/queue/join", h.joinQueue)
	mux.HandleFunc("/queue/leave", h.leaveQueue)
	mux.HandleFunc("/matches", h.listMatches)
	mux.HandleFunc("/leaderboard", h.leaderboard)

	// debug
	mux.HandleFunc("/debug/seed", h.seedPlayers)
	mux.HandleFunc("/debug/seed/start", h.seedStart)
	mux.HandleFunc("/debug/seed/stop", h.seedStop)

	mux.HandleFunc("/debug/seed/status", h.seedStatus)
	mux.HandleFunc("/debug/queue", h.queueInfo)
	mux.HandleFunc("/debug/queue/detail", h.queueDetail)

	return mux
}

func (h *Handler) queueInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	respond(w, 200, map[string]any{
		"ids": h.Store.ListQueueIDs(),
		"len": h.Store.QueueLen(),
	})
}

func (h *Handler) queueDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	q := h.Store.SnapshotQueueDetailed()
	type row struct {
		ID       string `json:"id"`
		MMR      int    `json:"mmr"`
		Ping     int    `json:"ping_ms"`
		WaitSec  int    `json:"wait_sec"`
		Tol      int    `json:"tol_now"`
		BestDiff int    `json:"best_possible_diff"`
	}
	res := make([]row, len(q))
	for i, p := range q {
		wait := time.Since(p.Joined)
		tol := matchmaker.MmrTolerance(wait)
		best := 1<<31 - 1
		for j, o := range q {
			if i == j {
				continue
			}
			if p.Ping > 120 || o.Ping > 120 {
				continue
			}
			d := utils.Abs(p.MMR - o.MMR)
			if d < best {
				best = d
			}
		}
		if best == 1<<31-1 {
			best = -1
		}
		res[i] = row{ID: p.ID, MMR: p.MMR, Ping: p.Ping, WaitSec: int(wait.Seconds()), Tol: tol, BestDiff: best}
	}
	respond(w, 200, res)
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func decode[T any](r *http.Request, dst *T) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
func respond(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if v != nil {
		json.NewEncoder(w).Encode(v)
	}
}

func (h *Handler) joinQueue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var in model.Player
	if err := decode(r, &in); err != nil {
		respond(w, 400, map[string]any{"error": err.Error()})
		return
	}
	if in.PingMS < 0 || in.MMR <= 0 {
		respond(w, 400, map[string]string{"error": "invalid mmr/ping"})
		return
	}
	id := h.Store.Enqueue(&in)
	respond(w, 200, map[string]any{"player_id": id, "queued": true})
}

func (h *Handler) leaveQueue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		respond(w, 400, map[string]string{"error": "missing id"})
		return
	}
	ok := h.Store.RemoveFromQueue(id)
	respond(w, 200, map[string]any{"removed": ok})
}

func (h *Handler) listMatches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	respond(w, 200, h.Store.GetMatches())
}

func (h *Handler) leaderboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	items, total := h.Store.GetLeaderboard(limit)
	respond(w, 200, model.LeaderboardResponse{
		Total:   total,
		Entries: items,
	})
}
