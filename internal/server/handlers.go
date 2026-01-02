package server

import (
	"GenericConcurrentWebServer/internal/model"
	"GenericConcurrentWebServer/internal/store"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Stats struct {
	mu        sync.Mutex
	requests  int64
	startTime time.Time
}

func NewStats() *Stats {
	return &Stats{startTime: time.Now()}
}

func (s *Stats) Inc() {
	s.mu.Lock()
	s.requests++
	s.mu.Unlock()
}

func (s *Stats) GetRequests() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

func NewRouter(store *store.Store[string, string], stats *Stats) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		stats.Inc()

		switch r.Method {
		case http.MethodPost:
			var req model.DataRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
				req.Key == "" || req.Value == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			store.Set(req.Key, req.Value)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(req)

		case http.MethodGet:
			json.NewEncoder(w).Encode(store.Snapshot())

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/data/", func(w http.ResponseWriter, r *http.Request) {
		stats.Inc()

		key := strings.TrimPrefix(r.URL.Path, "/data/")
		if key == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			if val, ok := store.Get(key); ok {
				json.NewEncoder(w).Encode(map[string]string{key: val})
			} else {
				w.WriteHeader(http.StatusNotFound)
			}

		case http.MethodDelete:
			if store.Delete(key) {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusNotFound)
			}

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		stats.Inc()

		resp := model.StatsResponse{
			Requests:      stats.GetRequests(),
			Keys:          store.Len(),
			UptimeSeconds: int64(time.Since(stats.startTime).Seconds()),
		}
		json.NewEncoder(w).Encode(resp)
	})

	return mux
}
