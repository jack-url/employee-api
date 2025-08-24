package main

import (
    "log"
    "net/http"

    "example.com/employee-api/db"
    "example.com/employee-api/routes"
    "github.com/gorilla/mux"
)

// Logging middleware to see all requests
func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("📝 %s %s from %s", r.Method, r.RequestURI, r.RemoteAddr)
        next.ServeHTTP(w, r)
    })
}

func main() {
    db.InitDB()

    r := mux.NewRouter()
    
    // Add the logging middleware
    r.Use(loggingMiddleware)
    
    routes.RegisterRoutes(r)

    log.Println("🚀 Server running on port 3000")
    log.Fatal(http.ListenAndServe(":3000", r))
}
