package models

import "time"

type Article struct {
ID            int              `json:"id" db:"article_id"`
Title         string           `json:"title" db:"title"`
Content       string           `json:"content" db:"content"`
Status        string           `json:"status" db:"status"`
CategoryID    int              `json:"category_id" db:"category_id"`
AuthorID      int              `json:"author_id" db:"author_id"`
ArchiveReason *string          `json:"archive_reason,omitempty" db:"archive_reason"`
CreatedAt     time.Time        `json:"created_at" db:"created_at"`
Versions      []ArticleVersion `json:"versions,omitempty"`
}

type ArticleVersion struct {
VersionID int       `json:"version_id" db:"version_id"`
ArticleID int       `json:"article_id" db:"article_id"`
Title     string    `json:"title" db:"title"`
Content   string    `json:"content" db:"content"`
EditedBy  int       `json:"edited_by" db:"edited_by"`
CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Category struct {
ID       int    `json:"id" db:"category_id"`
Name     string `json:"name" db:"name"`
ParentID *int   `json:"parent_id,omitempty" db:"parent_id"`
}

type ReportSummary struct {
TotalArticles int            `json:"total_articles"`
ByStatus      map[string]int `json:"by_status"`
ByCategory    map[int]int    `json:"by_category"`
}