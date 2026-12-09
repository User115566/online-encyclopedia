package service

import (
"errors"

"github.com/jmoiron/sqlx"
"online-encyclopedia/internal/dto"
"online-encyclopedia/internal/models"
)

type ArticleService struct {
DB *sqlx.DB
}

func (s *ArticleService) GetAllArticles() ([]dto.ArticleResponse, error) {
var articles []models.Article
err := s.DB.Select(&articles, "SELECT article_id, title, content, status, category_id, author_id, archive_reason, created_at FROM articles ORDER BY article_id")
if err != nil {
return nil, err
}
var resp []dto.ArticleResponse
for _, a := range articles {
resp = append(resp, mapArticleToDTO(a, nil))
}
return resp, nil
}

func (s *ArticleService) GetArticleByID(id int) (*dto.ArticleResponse, error) {
var a models.Article
err := s.DB.Get(&a, "SELECT article_id, title, content, status, category_id, author_id, archive_reason, created_at FROM articles WHERE article_id=$1", id)
if err != nil {
return nil, err
}
var versions []models.ArticleVersion
_ = s.DB.Select(&versions, "SELECT version_id, article_id, title, content, edited_by, created_at FROM article_versions WHERE article_id=$1 ORDER BY version_id", id)

var vDTOs []dto.ArticleVersionDTO
for _, v := range versions {
vDTOs = append(vDTOs, dto.ArticleVersionDTO{
VersionID: v.VersionID,
Title:     v.Title,
Content:   v.Content,
EditedBy:  v.EditedBy,
CreatedAt: v.CreatedAt,
})
}
res := mapArticleToDTO(a, vDTOs)
return &res, nil
}

func (s *ArticleService) CreateArticle(req dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
if req.Title == "" || req.Content == "" {
return nil, errors.New("title and content are required")
}
a := models.Article{
Title:      req.Title,
Content:    req.Content,
Status:     "draft",
CategoryID: req.CategoryID,
AuthorID:   req.AuthorID,
}
query := `INSERT INTO articles (title, content, status, category_id, author_id)
          VALUES ($1, $2, $3, $4, $5) RETURNING article_id, created_at`
err := s.DB.QueryRow(query, a.Title, a.Content, a.Status, a.CategoryID, a.AuthorID).Scan(&a.ID, &a.CreatedAt)
if err != nil {
return nil, err
}
res := mapArticleToDTO(a, nil)
return &res, nil
}

func (s *ArticleService) UpdateArticle(id int, req dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
var current models.Article
if err := s.DB.Get(&current, "SELECT article_id, title, content, status, category_id, author_id, archive_reason, created_at FROM articles WHERE article_id=$1", id); err != nil {
return nil, err
}
if (req.Title != "" && req.Title != current.Title) || (req.Content != "" && req.Content != current.Content) {
_, _ = s.DB.Exec("INSERT INTO article_versions (article_id, title, content, edited_by) VALUES ($1, $2, $3, $4)",
current.ID, current.Title, current.Content, current.AuthorID)
}
if req.Title != "" {
current.Title = req.Title
}
if req.Content != "" {
current.Content = req.Content
}
if req.Status != "" {
current.Status = req.Status
}
if req.CategoryID != 0 {
current.CategoryID = req.CategoryID
}
if req.ArchiveReason != nil {
current.ArchiveReason = req.ArchiveReason
}
_, err := s.DB.Exec("UPDATE articles SET title=$1, content=$2, status=$3, category_id=$4, archive_reason=$5 WHERE article_id=$6",
current.Title, current.Content, current.Status, current.CategoryID, current.ArchiveReason, id)
if err != nil {
return nil, err
}
res := mapArticleToDTO(current, nil)
return &res, nil
}

func (s *ArticleService) DeleteArticle(id int) error {
res, err := s.DB.Exec("DELETE FROM articles WHERE article_id=$1", id)
if err != nil {
return err
}
if rows, _ := res.RowsAffected(); rows == 0 {
return errors.New("article not found")
}
return nil
}

func (s *ArticleService) GetCategories() ([]models.Category, error) {
var categories []models.Category
err := s.DB.Select(&categories, "SELECT category_id, name, parent_id FROM categories ORDER BY category_id")
return categories, err
}

func (s *ArticleService) GetReportSummary() (*dto.ReportSummaryResponse, error) {
var articles []models.Article
if err := s.DB.Select(&articles, "SELECT status, category_id FROM articles"); err != nil {
return nil, err
}
summary := &dto.ReportSummaryResponse{
TotalArticles: len(articles),
ByStatus:      make(map[string]int),
ByCategory:    make(map[int]int),
}
for _, a := range articles {
summary.ByStatus[a.Status]++
summary.ByCategory[a.CategoryID]++
}
return summary, nil
}

func mapArticleToDTO(a models.Article, versions []dto.ArticleVersionDTO) dto.ArticleResponse {
return dto.ArticleResponse{
ID:            a.ID,
Title:         a.Title,
Content:       a.Content,
Status:        a.Status,
CategoryID:    a.CategoryID,
AuthorID:      a.AuthorID,
ArchiveReason: a.ArchiveReason,
CreatedAt:     a.CreatedAt,
Versions:      versions,
}
}