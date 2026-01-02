package worker

import (
	"log"
	"time"
)

func Start(store *store.Store[string, string], stats *server.Stats, stop <-chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Printf(
				"[WORKER] requests=%d keys=%d",
				stats.GetRequests(),
				store.Len(),
			)
		case <-stop:
			log.Println("[WORKER] stopped")
			return
		}
	}
}
