package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/hello", helloHandler)

	port := ":8080"
	fmt.Printf("Server running at http://localhost%s\n", port)
	http.ListenAndServe(port, nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>Go + htmx</title>
		<script src="https://unpkg.com/htmx.org@1.9.10"></script>
	</head>
	<body>
		<h1>Hello World</h1>

		<button 
			hx-get="/hello?name=Sean"
			hx-target="#result"
			hx-swap="innerHTML">
			Click Me
		</button>

		<div id="result"></div>
	</body>
	</html>
	`
	fmt.Fprint(w, html)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "friend"
	}
	fmt.Fprintf(w, "<h1>Hello, %s!</h1>", name)
}
