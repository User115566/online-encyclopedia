package dto

import "time"

type CreateArticleRequest struct {
Title      string `json:"title" example:"Архитектура Go"`
Content    string `json:"content" example:"Описание слоистой архитектуры"`
CategoryID int    `json:"category_id" example:"1"`
AuthorID   int    `json:"author_id" example:"1"`
}

type UpdateArticleRequest struct {
Title         string  `json:"title" example:"Обновлённый заголовок"`
Content       string  `json:"content" example:"Новый текст статьи"`
Status        string  `json:"status" example:"published"`
CategoryID    int     `json:"category_id" example:"1"`
ArchiveReason *string `json:"archive_reason,omitempty" example:"Устаревшая информация"`
}

type ArticleVersionDTO struct {
VersionID int       `json:"version_id"`
Title     string    `json:"title"`
Content   string    `json:"content"`
EditedBy  int       `json:"edited_by"`
CreatedAt time.Time `json:"created_at"`
}

type ArticleResponse struct {
ID            int                 `json:"id"`
Title         string              `json:"title"`
Content       string              `json:"content"`
Status        string              `json:"status"`
CategoryID    int                 `json:"category_id"`
AuthorID      int                 `json:"author_id"`
ArchiveReason *string             `json:"archive_reason,omitempty"`
CreatedAt     time.Time           `json:"created_at"`
Versions      []ArticleVersionDTO `json:"versions,omitempty"`
}

type ReportSummaryResponse struct {
TotalArticles int            `json:"total_articles"`
ByStatus      map[string]int `json:"by_status"`
ByCategory    map[int]int    `json:"by_category"`
}