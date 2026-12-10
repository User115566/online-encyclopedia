package handlers

import (
"encoding/json"
"net/http"
"strconv"

"github.com/gorilla/mux"
"online-encyclopedia/internal/dto"
"online-encyclopedia/internal/service"
)

type Handler struct {
Service *service.ArticleService
}

// GetArticles godoc
// @Summary Получить список всех статей
// @Tags articles
// @Produce json
// @Success 200 {array} dto.ArticleResponse
// @Router /api/articles [get]
func (h *Handler) GetArticles(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
articles, err := h.Service.GetAllArticles()
if err != nil {
http.Error(w, `{"error":"Failed to fetch articles"}`, http.StatusInternalServerError)
return
}
json.NewEncoder(w).Encode(articles)
}

// GetArticleByID godoc
// @Summary Получить статью по ID (с историей версий)
// @Tags articles
// @Produce json
// @Param id path int true "ID статьи"
// @Success 200 {object} dto.ArticleResponse
// @Failure 404 {object} map[string]string
// @Router /api/articles/{id} [get]
func (h *Handler) GetArticleByID(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
article, err := h.Service.GetArticleByID(id)
if err != nil {
http.Error(w, `{"error":"Article not found"}`, http.StatusNotFound)
return
}
json.NewEncoder(w).Encode(article)
}

// CreateArticle godoc
// @Summary Создать новую статью (черновик)
// @Tags articles
// @Accept json
// @Produce json
// @Param input body dto.CreateArticleRequest true "Данные новой статьи"
// @Success 201 {object} dto.ArticleResponse
// @Failure 400 {object} map[string]string
// @Router /api/articles [post]
func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
var req dto.CreateArticleRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
return
}
created, err := h.Service.CreateArticle(req)
if err != nil {
http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
return
}
w.WriteHeader(http.StatusCreated)
json.NewEncoder(w).Encode(created)
}

// UpdateArticle godoc
// @Summary Обновить статью (редактирование, рецензирование, архивирование)
// @Tags articles
// @Accept json
// @Produce json
// @Param id path int true "ID статьи"
// @Param input body dto.UpdateArticleRequest true "Обновляемые поля"
// @Success 200 {object} dto.ArticleResponse
// @Router /api/articles/{id} [put]
func (h *Handler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
var req dto.UpdateArticleRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
return
}
updated, err := h.Service.UpdateArticle(id, req)
if err != nil {
http.Error(w, `{"error":"Failed to update article"}`, http.StatusInternalServerError)
return
}
json.NewEncoder(w).Encode(updated)
}

// DeleteArticle godoc
// @Summary Удалить статью по ID
// @Tags articles
// @Param id path int true "ID статьи"
// @Success 204 "No Content"
// @Router /api/articles/{id} [delete]
func (h *Handler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
id, err := strconv.Atoi(mux.Vars(r)["id"])
if err != nil {
http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
return
}
if err := h.Service.DeleteArticle(id); err != nil {
http.Error(w, `{"error":"Article not found"}`, http.StatusNotFound)
return
}
w.WriteHeader(http.StatusNoContent)
}

// GetCategories godoc
// @Summary Получить список категорий
// @Tags categories
// @Produce json
// @Success 200 {array} models.Category
// @Router /api/categories [get]
func (h *Handler) GetCategories(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
categories, err := h.Service.GetCategories()
if err != nil {
http.Error(w, `{"error":"Failed to fetch categories"}`, http.StatusInternalServerError)
return
}
json.NewEncoder(w).Encode(categories)
}

// GetReportSummary godoc
// @Summary Получить сводный отчёт по статьям
// @Tags reports
// @Produce json
// @Success 200 {object} dto.ReportSummaryResponse
// @Router /api/reports/summary [get]
func (h *Handler) GetReportSummary(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
summary, err := h.Service.GetReportSummary()
if err != nil {
http.Error(w, `{"error":"Failed to build report"}`, http.StatusInternalServerError)
return
}
json.NewEncoder(w).Encode(summary)
}