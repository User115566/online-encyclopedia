package main

import (
"log"
"net/http"

"github.com/gorilla/mux"
"online-encyclopedia/internal/handlers"
)

func main() {
r := mux.NewRouter()

r.HandleFunc("/api/articles", handlers.GetArticles).Methods("GET")
r.HandleFunc("/api/articles/{id}", handlers.GetArticleByID).Methods("GET")
r.HandleFunc("/api/articles", handlers.CreateArticle).Methods("POST")
r.HandleFunc("/api/articles/{id}", handlers.UpdateArticle).Methods("PUT")
r.HandleFunc("/api/articles/{id}", handlers.DeleteArticle).Methods("DELETE")
r.HandleFunc("/api/categories", handlers.GetCategories).Methods("GET")

r.HandleFunc("/api/articles/{id}/versions", handlers.GetArticleVersions).Methods("GET")
r.HandleFunc("/api/articles/{id}/review", handlers.ReviewArticle).Methods("PATCH")
r.HandleFunc("/api/articles/{id}/archive", handlers.ArchiveArticle).Methods("PATCH")
r.HandleFunc("/api/reports/summary", handlers.GetReportSummary).Methods("GET")

log.Println("Server started at http://localhost:8080")
if err := http.ListenAndServe(":8080", r); err != nil {
log.Fatal(err)
}
}
