package api

import (
	"fmt"
	"net/http"
	"server-api/internal/config"
	"server-api/internal/db"
	"strings"
)

func ExecServer() {
	mux := http.NewServeMux()
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/health", health)

	conn, err := db.DbCon(&cfg.DB)
	if err != nil {
		panic(err)
	}
	fmt.Println("connected to db", conn)

	addr := cfg.Port
	if !strings.HasPrefix(addr, ":") {
		addr = ":" + addr
	}

	fmt.Printf("Server listening at %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		panic(err)
	}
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
