package models

type Article struct {
ID            int    `json:"id"`
Title         string `json:"title"`
Content       string `json:"content"`
Status        string `json:"status"`
CategoryID    int    `json:"category_id"`
AuthorID      int    `json:"author_id"`
ArchiveReason string `json:"archive_reason,omitempty"`
}

type ArticleVersion struct {
VersionID int    `json:"version_id"`
ArticleID int    `json:"article_id"`
Title     string `json:"title"`
Content   string `json:"content"`
EditedBy  int    `json:"edited_by"`
}

type Category struct {
ID       int    `json:"id"`
Name     string `json:"name"`
ParentID *int   `json:"parent_id,omitempty"`
}

type ReviewRequest struct {
Action  string `json:"action"`
Comment string `json:"comment,omitempty"`
}

type ArchiveRequest struct {
Reason string `json:"reason"`
}

type ReportSummary struct {
TotalArticles int            `json:"total_articles"`
ByStatus      map[string]int `json:"by_status"`
ByCategory    map[int]int    `json:"by_category"`
}
