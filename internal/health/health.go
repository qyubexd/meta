package health

import (
	"fmt"
	"log"
	"net/http"
)

// Start serves a simple health check on the given port.
func Start(port string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	go func() {
		if err := http.ListenAndServe(":"+port, mux); err != nil {
			log.Printf("health server stopped: %v", err)
		}
	}()
}
