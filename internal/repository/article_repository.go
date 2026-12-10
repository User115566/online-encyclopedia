package repository

import (
"errors"

"github.com/jmoiron/sqlx"
"online-encyclopedia/internal/models"
)

type ArticleRepository struct {
DB *sqlx.DB
}

func (r *ArticleRepository) GetAllArticles() ([]models.Article, error) {
var articles []models.Article
err := r.DB.Select(&articles, "SELECT article_id, title, content, status, category_id, author_id, archive_reason, created_at FROM articles ORDER BY article_id")
return articles, err
}

func (r *ArticleRepository) GetArticleByID(id int) (*models.Article, error) {
var a models.Article
err := r.DB.Get(&a, "SELECT article_id, title, content, status, category_id, author_id, archive_reason, created_at FROM articles WHERE article_id=$1", id)
if err != nil {
return nil, err
}
return &a, nil
}

func (r *ArticleRepository) GetArticleVersions(articleID int) ([]models.ArticleVersion, error) {
var versions []models.ArticleVersion
err := r.DB.Select(&versions, "SELECT version_id, article_id, title, content, edited_by, created_at FROM article_versions WHERE article_id=$1 ORDER BY version_id", articleID)
return versions, err
}
func (r *ArticleRepository) CreateArticle(a *models.Article) error {
query := `INSERT INTO articles (title, content, status, category_id, author_id)
          VALUES ($1, $2, $3, $4, $5) RETURNING article_id, created_at`
return r.DB.QueryRow(query, a.Title, a.Content, a.Status, a.CategoryID, a.AuthorID).Scan(&a.ID, &a.CreatedAt)
}

func (r *ArticleRepository) SaveArticleVersion(articleID int, title, content string, editedBy int) error {
_, err := r.DB.Exec("INSERT INTO article_versions (article_id, title, content, edited_by) VALUES ($1, $2, $3, $4)",
articleID, title, content, editedBy)
return err
}

func (r *ArticleRepository) UpdateArticle(a *models.Article) error {
_, err := r.DB.Exec("UPDATE articles SET title=$1, content=$2, status=$3, category_id=$4, archive_reason=$5 WHERE article_id=$6",
a.Title, a.Content, a.Status, a.CategoryID, a.ArchiveReason, a.ID)
return err
}

func (r *ArticleRepository) DeleteArticle(id int) error {
res, err := r.DB.Exec("DELETE FROM articles WHERE article_id=$1", id)
if err != nil {
return err
}
if rows, _ := res.RowsAffected(); rows == 0 {
return errors.New("article not found")
}
return nil
}

func (r *ArticleRepository) GetCategories() ([]models.Category, error) {
var categories []models.Category
err := r.DB.Select(&categories, "SELECT category_id, name, parent_id FROM categories ORDER BY category_id")
return categories, err
}