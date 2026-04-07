package main

import (
	"fmt"
	"net/http"

	_ "golang.org/x/net/http2"
	_ "github.com/opencontainers/runc/libcontainer"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	http.ListenAndServe(":8080", nil)
}
