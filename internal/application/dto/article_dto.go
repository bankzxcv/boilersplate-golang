package dto

import "github.com/bankzxcv/streamproject/internal/domain/entity"

// CreateArticleRequest represents the request to create an article
type CreateArticleRequest struct {
	Title   string   `json:"title" validate:"required,min=3,max=200"`
	Content string   `json:"content" validate:"required,min=10,max=10000"`
	Author  string   `json:"author" validate:"required,email"`
	Status  string   `json:"status" validate:"required,oneof=draft published"`
	Tags    []string `json:"tags" validate:"max=10,dive,min=2,max=30"`
}

// UpdateArticleRequest represents the request to update an article
type UpdateArticleRequest struct {
	Title   *string  `json:"title,omitempty" validate:"omitempty,min=3,max=200"`
	Content *string  `json:"content,omitempty" validate:"omitempty,min=10,max=10000"`
	Status  *string  `json:"status,omitempty" validate:"omitempty,oneof=draft published archived"`
	Tags    []string `json:"tags,omitempty" validate:"omitempty,max=10,dive,min=2,max=30"`
}

// ArticleResponse represents the response for an article
type ArticleResponse struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Content   string   `json:"content"`
	Author    string   `json:"author"`
	Status    string   `json:"status"`
	Tags      []string `json:"tags"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// ArticleListResponse represents a list of articles
type ArticleListResponse struct {
	Articles []ArticleResponse `json:"articles"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// ToEntity converts CreateArticleRequest to Article entity
func (r *CreateArticleRequest) ToEntity() *entity.Article {
	article := entity.NewArticle(r.Title, r.Content, r.Author, r.Status)
	if len(r.Tags) > 0 {
		article.Tags = r.Tags
	}
	return article
}

// FromEntity converts Article entity to ArticleResponse
func FromArticleEntity(article *entity.Article) ArticleResponse {
	return ArticleResponse{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		Author:    article.Author,
		Status:    article.Status,
		Tags:      article.Tags,
		CreatedAt: article.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: article.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// FromArticleEntities converts a slice of Article entities to ArticleListResponse
func FromArticleEntities(articles []*entity.Article, total, page, pageSize int) ArticleListResponse {
	responses := make([]ArticleResponse, len(articles))
	for i, article := range articles {
		responses[i] = FromArticleEntity(article)
	}

	return ArticleListResponse{
		Articles: responses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
}
