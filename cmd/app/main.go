package main

import (
"log"
"net/http"

"github.com/gorilla/mux"
"online-encyclopedia/internal/db"
"online-encyclopedia/internal/handlers"
)

func main() {
database := db.Connect()
defer database.Close()

h := &handlers.Handler{DB: database}
r := mux.NewRouter()

r.HandleFunc("/api/articles", h.GetArticles).Methods("GET")
r.HandleFunc("/api/articles/{id}", h.GetArticleByID).Methods("GET")
r.HandleFunc("/api/articles", h.CreateArticle).Methods("POST")
r.HandleFunc("/api/articles/{id}", h.UpdateArticle).Methods("PUT")
r.HandleFunc("/api/articles/{id}", h.DeleteArticle).Methods("DELETE")
r.HandleFunc("/api/categories", h.GetCategories).Methods("GET")
r.HandleFunc("/api/reports/summary", h.GetReportSummary).Methods("GET")

log.Println("Server with PostgreSQL started at http://localhost:8080")
if err := http.ListenAndServe(":8080", r); err != nil {
log.Fatal(err)
}
}