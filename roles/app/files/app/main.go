package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>{{.Message}}</title>
  <style>
    body { margin: 0; height: 100vh; display: flex; flex-direction: column;
           align-items: center; justify-content: center;
           font-family: sans-serif; background: {{.Color}}; }
    h1 { font-size: 3rem; margin: 0 0 1rem; }
    p  { font-size: 1.5rem; margin: 0; }
  </style>
</head>
<body>
  <h1>{{.Message}}</h1>
  <p>Powered by <strong>{{.Hostname}}</strong> on port <strong>{{.Port}}</strong></p>
</body>
</html>
`))

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := getenv("APP_PORT", "8080")
	message := getenv("APP_MESSAGE", "Hello my friends")
	color := template.CSS(getenv("APP_COLOR", "white"))
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		page.Execute(w, map[string]any{
			"Message":  message,
			"Color":    color,
			"Hostname": hostname,
			"Port":     port,
		})
	})

	addr := "0.0.0.0:" + port
	log.Printf("Listening on %s (message=%q, color=%q)", addr, message, color)
	log.Fatal(http.ListenAndServe(addr, mux))
}
