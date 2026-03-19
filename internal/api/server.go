package api

import (
	"fmt"
	"net/http"
)

func ExecServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("POST /users", createUser)
	fmt.Println("Server listening at port 8080")
	http.ListenAndServe(":8080", mux)
}

func handleRoot(w http.ResponseWriter,
	 r *http.Request,
	 ) {
	fmt.Fprintf(w, "Hello world")
}

