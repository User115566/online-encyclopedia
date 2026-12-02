package handlers

import (
"encoding/json"
"net/http"
"strconv"

"github.com/gorilla/mux"
"online-encyclopedia/internal/models"
)

var articles = []models.Article{
{ID: 1, Title: "Язык программирования Go", Content: "Компилируемый многопоточный язык от Google.", Status: "published", CategoryID: 1, AuthorID: 1},
{ID: 2, Title: "REST API", Content: "Архитектурный стиль взаимодействия компонентов.", Status: "draft", CategoryID: 1, AuthorID: 1},
}

var categories = []models.Category{
{ID: 1, Name: "Информационные технологии"},
{ID: 2, Name: "Естественные науки"},
}

func GetArticles(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
json.NewEncoder(w).Encode(articles)
}

func GetArticleByID(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
params := mux.Vars(r)
id, err := strconv.Atoi(params["id"])
if err != nil {
http.Error(w, `{"error":"Некорректный ID"}`, http.StatusBadRequest)
return
}
for _, item := range articles {
if item.ID == id {
json.NewEncoder(w).Encode(item)
return
}
}
http.Error(w, `{"error":"Статья не найдена"}`, http.StatusNotFound)
}

func CreateArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
var newArticle models.Article
if err := json.NewDecoder(r.Body).Decode(&newArticle); err != nil {
http.Error(w, `{"error":"Ошибка чтения JSON"}`, http.StatusBadRequest)
return
}
newArticle.ID = len(articles) + 1
if newArticle.Status == "" {
newArticle.Status = "draft"
}
articles = append(articles, newArticle)
w.WriteHeader(http.StatusCreated)
json.NewEncoder(w).Encode(newArticle)
}

func UpdateArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
params := mux.Vars(r)
id, err := strconv.Atoi(params["id"])
if err != nil {
http.Error(w, `{"error":"Некорректный ID"}`, http.StatusBadRequest)
return
}
for i, item := range articles {
if item.ID == id {
var updated models.Article
if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
http.Error(w, `{"error":"Ошибка чтения JSON"}`, http.StatusBadRequest)
return
}
updated.ID = id
articles[i] = updated
json.NewEncoder(w).Encode(updated)
return
}
}
http.Error(w, `{"error":"Статья не найдена"}`, http.StatusNotFound)
}

func DeleteArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
params := mux.Vars(r)
id, err := strconv.Atoi(params["id"])
if err != nil {
http.Error(w, `{"error":"Некорректный ID"}`, http.StatusBadRequest)
return
}
for i, item := range articles {
if item.ID == id {
articles = append(articles[:i], articles[i+1:]...)
w.WriteHeader(http.StatusNoContent)
return
}
}
http.Error(w, `{"error":"Статья не найдена"}`, http.StatusNotFound)
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
json.NewEncoder(w).Encode(categories)
}
