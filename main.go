package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/hello", helloHandler)

	port := ":8080"
	fmt.Printf("Server running at http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		names := []string{"friend", "buddy", "pal", "no-name", "world"}
		name = names[rand.Intn(len(names))]
	}
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, "<p class='response'>Hello, %s! 👋</p>", name)
}
