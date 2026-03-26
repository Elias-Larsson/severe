package api

import (
	"fmt"
	"net/http"
	"server-api/internal/config"
)

func ExecServer() {
	mux := http.NewServeMux()
	cfg, err := config.LoadConfig()

	if(err != nil) {
		panic(err)
	}
	
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/health", health)
	
	go http.ListenAndServe(cfg.Port, mux)
	fmt.Printf("Server listening at port %v\n", cfg.Port)
}

func handleRoot(w http.ResponseWriter,
	r *http.Request,
) {
	fmt.Fprintf(w, "Hello world")
}

func health(w http.ResponseWriter,
	r *http.Request,
) {
	w.Write([]byte(`{"status": "ok"}`))
}
