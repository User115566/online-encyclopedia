package handlers

import (
"encoding/json"
"net/http"
"strconv"

"github.com/gorilla/mux"
"github.com/jmoiron/sqlx"
"online-encyclopedia/internal/models"
)

type Handler struct {
DB *sqlx.DB
}

func (h *Handler) GetArticles(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
var articles []models.Article
err := h.DB.Select(&articles, "SELECT article_id, title, content, status, category_id, author_id, archive_reason, created_at FROM articles ORDER BY article_id")
if err != nil {
http.Error(w, `{"error":"Failed to fetch articles"}`, http.StatusInternalServerError)
return
}
json.NewEncoder(w).Encode(articles)
}

func (h *Handler) GetArticleByID(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
var article models.Article
err = h.DB.Get(&article, "SELECT article_id, title, content, status, category_id, author_id, archive_reason, created_at FROM articles WHERE article_id=$1", id)
if err != nil {
http.Error(w, `{"error":"Article not found"}`, http.StatusNotFound)
return
}
_ = h.DB.Select(&article.Versions, "SELECT version_id, article_id, title, content, edited_by, created_at FROM article_versions WHERE article_id=$1 ORDER BY version_id", id)
json.NewEncoder(w).Encode(article)
}

func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
var a models.Article
if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
return
}
a.Status = "draft"
query := `INSERT INTO articles (title, content, status, category_id, author_id)
          VALUES ($1, $2, $3, $4, $5) RETURNING article_id, created_at`
err := h.DB.QueryRow(query, a.Title, a.Content, a.Status, a.CategoryID, a.AuthorID).Scan(&a.ID, &a.CreatedAt)
if err != nil {
http.Error(w, `{"error":"Failed to create article in DB"}`, http.StatusInternalServerError)
return
}
w.WriteHeader(http.StatusCreated)
json.NewEncoder(w).Encode(a)
}

func (h *Handler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
var current models.Article
if err := h.DB.Get(&current, "SELECT article_id, title, content, status, category_id, author_id, archive_reason FROM articles WHERE article_id=$1", id); err != nil {
http.Error(w, `{"error":"Article not found"}`, http.StatusNotFound)
return
}
var updated models.Article
if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
return
}
if (updated.Title != "" && updated.Title != current.Title) || (updated.Content != "" && updated.Content != current.Content) {
_, _ = h.DB.Exec("INSERT INTO article_versions (article_id, title, content, edited_by) VALUES ($1, $2, $3, $4)",
current.ID, current.Title, current.Content, current.AuthorID)
}
if updated.Title != "" {
current.Title = updated.Title
}
if updated.Content != "" {
current.Content = updated.Content
}
if updated.Status != "" {
current.Status = updated.Status
}
if updated.CategoryID != 0 {
current.CategoryID = updated.CategoryID
}
if updated.ArchiveReason != nil {
current.ArchiveReason = updated.ArchiveReason
}
_, err = h.DB.Exec("UPDATE articles SET title=$1, content=$2, status=$3, category_id=$4, archive_reason=$5 WHERE article_id=$6",
current.Title, current.Content, current.Status, current.CategoryID, current.ArchiveReason, id)
if err != nil {
http.Error(w, `{"error":"Failed to update article"}`, http.StatusInternalServerError)
return
}
json.NewEncoder(w).Encode(current)
}

func (h *Handler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
res, err := h.DB.Exec("DELETE FROM articles WHERE article_id=$1", id)
if err != nil {
http.Error(w, `{"error":"Failed to delete article"}`, http.StatusInternalServerError)
return
}
if rows, _ := res.RowsAffected(); rows == 0 {
http.Error(w, `{"error":"Article not found"}`, http.StatusNotFound)
return
}
w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetCategories(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
var categories []models.Category
err := h.DB.Select(&categories, "SELECT category_id, name, parent_id FROM categories ORDER BY category_id")
if err != nil {
http.Error(w, `{"error":"Failed to fetch categories"}`, http.StatusInternalServerError)
return
}
json.NewEncoder(w).Encode(categories)
}

func (h *Handler) GetReportSummary(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
var articles []models.Article
if err := h.DB.Select(&articles, "SELECT status, category_id FROM articles"); err != nil {
http.Error(w, `{"error":"Failed to build report"}`, http.StatusInternalServerError)
return
}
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