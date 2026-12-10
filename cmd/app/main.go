package main

import (
"log"
"net/http"

"github.com/gorilla/mux"
httpSwagger "github.com/swaggo/http-swagger"
_ "online-encyclopedia/docs"
"online-encyclopedia/internal/db"
"online-encyclopedia/internal/handlers"
"online-encyclopedia/internal/repository"
"online-encyclopedia/internal/service"
)

// @title Online Encyclopedia REST API
// @version 1.0
// @description API информационной системы «Онлайн-энциклопедия»
// @host localhost:8080
// @BasePath /
func main() {
database := db.Connect()
defer database.Close()

articleRepo := &repository.ArticleRepository{DB: database}
articleService := &service.ArticleService{Repo: articleRepo}
h := &handlers.Handler{Service: articleService}

r := mux.NewRouter()

r.HandleFunc("/api/articles", h.GetArticles).Methods("GET")
r.HandleFunc("/api/articles/{id}", h.GetArticleByID).Methods("GET")
r.HandleFunc("/api/articles", h.CreateArticle).Methods("POST")
r.HandleFunc("/api/articles/{id}", h.UpdateArticle).Methods("PUT")
r.HandleFunc("/api/articles/{id}", h.DeleteArticle).Methods("DELETE")
r.HandleFunc("/api/categories", h.GetCategories).Methods("GET")
r.HandleFunc("/api/reports/summary", h.GetReportSummary).Methods("GET")

r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

log.Println("Server with Repository layer & Swagger UI started at http://localhost:8080/swagger/index.html")
if err := http.ListenAndServe(":8080", r); err != nil {
log.Fatal(err)
}
}