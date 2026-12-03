package handlers

import (
"encoding/json"
"net/http"
"strconv"

"github.com/gorilla/mux"
"online-encyclopedia/internal/models"
)

var articles = []models.Article{
{
ID: 1, Title: "Go Programming Language", Content: "Compiled language by Google.",
Status: "published", CategoryID: 1, AuthorID: 1,
Versions: []models.ArticleVersion{
{VersionID: 1, Title: "Go Language Draft", Content: "Initial draft text.", EditedBy: 1},
},
},
{
ID: 2, Title: "REST API", Content: "Architectural style for web services.",
Status: "pending_review", CategoryID: 1, AuthorID: 1,
},
}

var categories = []models.Category{
{ID: 1, Name: "IT and Programming"},
{ID: 2, Name: "Natural Sciences"},
}

func GetArticles(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
json.NewEncoder(w).Encode(articles)
}

func GetArticleByID(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
for _, item := range articles {
if item.ID == id {
json.NewEncoder(w).Encode(item)
return
}
}
http.Error(w, `{"error":"Article not found"}`, http.StatusNotFound)
}

func CreateArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
var newArticle models.Article
if err := json.NewDecoder(r.Body).Decode(&newArticle); err != nil {
http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
return
}
newArticle.ID = len(articles) + 1
newArticle.Status = "draft"
articles = append(articles, newArticle)
w.WriteHeader(http.StatusCreated)
json.NewEncoder(w).Encode(newArticle)
}

func UpdateArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
for i, item := range articles {
if item.ID == id {
var updated models.Article
if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
return
}

// Если изменился заголовок или текст — сохраняем прошлую версию в историю
if (updated.Title != "" && updated.Title != item.Title) || (updated.Content != "" && updated.Content != item.Content) {
oldVersion := models.ArticleVersion{
VersionID: len(item.Versions) + 1,
Title:     item.Title,
Content:   item.Content,
EditedBy:  item.AuthorID,
}
item.Versions = append(item.Versions, oldVersion)
}

if updated.Title != "" {
item.Title = updated.Title
}
if updated.Content != "" {
item.Content = updated.Content
}
if updated.Status != "" {
item.Status = updated.Status
}
if updated.CategoryID != 0 {
item.CategoryID = updated.CategoryID
}
if updated.ArchiveReason != "" {
item.ArchiveReason = updated.ArchiveReason
}

articles[i] = item
json.NewEncoder(w).Encode(item)
return
}
}
http.Error(w, `{"error":"Article not found"}`, http.StatusNotFound)
}

func DeleteArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
for i, item := range articles {
if item.ID == id {
articles = append(articles[:i], articles[i+1:]...)
w.WriteHeader(http.StatusNoContent)
return
}
}
http.Error(w, `{"error":"Article not found"}`, http.StatusNotFound)
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
json.NewEncoder(w).Encode(categories)
}

func GetReportSummary(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
summary := models.ReportSummary{
TotalArticles: len(articles),
ByStatus:      make(map[string]int),
ByCategory:    make(map[int]int),
}
for _, a := range articles {
summary.ByStatus[a.Status]++
summary.ByCategory[a.CategoryID]++
}
json.NewEncoder(w).Encode(summary)
}
