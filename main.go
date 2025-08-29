package main

import (
	"log"
	"net/http"

	"example.com/employee-api/db"
	"example.com/employee-api/routes"

	"github.com/gorilla/mux"
)

// loggingMiddleware logs all incoming requests (method + path)
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Received request: %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Initialize database
	db.InitDB()

	// Create router and register middleware
	r := mux.NewRouter()
	r.Use(loggingMiddleware)

	// Register routes from routes package
	routes.RegisterRoutes(r)

	// Print all registered routes (optional debug)
	log.Println("Registered routes:")
	r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		tmpl, _ := route.GetPathTemplate()
		methods, _ := route.GetMethods()
		log.Printf("👉 Route: %s | Methods: %v", tmpl, methods)
		return nil
	})

	// Start the server
	log.Println(" Server running on port 3000")
	log.Fatal(http.ListenAndServe(":3000", r))
}
