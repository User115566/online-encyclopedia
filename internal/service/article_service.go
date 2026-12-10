package service

import (
"errors"

"online-encyclopedia/internal/dto"
"online-encyclopedia/internal/models"
"online-encyclopedia/internal/repository"
)

type ArticleService struct {
Repo *repository.ArticleRepository
}

func (s *ArticleService) GetAllArticles() ([]dto.ArticleResponse, error) {
articles, err := s.Repo.GetAllArticles()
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
a, err := s.Repo.GetArticleByID(id)
if err != nil {
return nil, err
}
versions, _ := s.Repo.GetArticleVersions(id)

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
res := mapArticleToDTO(*a, vDTOs)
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
if err := s.Repo.CreateArticle(&a); err != nil {
return nil, err
}
res := mapArticleToDTO(a, nil)
return &res, nil
}
func (s *ArticleService) UpdateArticle(id int, req dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
current, err := s.Repo.GetArticleByID(id)
if err != nil {
return nil, err
}
if (req.Title != "" && req.Title != current.Title) || (req.Content != "" && req.Content != current.Content) {
_ = s.Repo.SaveArticleVersion(current.ID, current.Title, current.Content, current.AuthorID)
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
if err := s.Repo.UpdateArticle(current); err != nil {
return nil, err
}
res := mapArticleToDTO(*current, nil)
return &res, nil
}

func (s *ArticleService) DeleteArticle(id int) error {
return s.Repo.DeleteArticle(id)
}

func (s *ArticleService) GetCategories() ([]models.Category, error) {
return s.Repo.GetCategories()
}

func (s *ArticleService) GetReportSummary() (*dto.ReportSummaryResponse, error) {
articles, err := s.Repo.GetAllArticles()
if err != nil {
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