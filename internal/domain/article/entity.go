package article

import (
	"time"

	"github.com/google/uuid"
)

// Article represents the core article entity in the domain
type Article struct {
	ID        string    `json:"id" bson:"_id" gorm:"primaryKey"`
	Title     string    `json:"title" bson:"title" gorm:"type:varchar(200);not null" validate:"required,min=3,max=200"`
	Content   string    `json:"content" bson:"content" gorm:"type:text;not null" validate:"required,min=10"`
	Author    string    `json:"author" bson:"author" gorm:"type:varchar(100);not null" validate:"required"`
	Status    string    `json:"status" bson:"status" gorm:"type:varchar(20);not null;default:'draft'" validate:"required,oneof=draft published archived"`
	Tags      []string  `json:"tags,omitempty" bson:"tags,omitempty" gorm:"-"`
	CreatedAt time.Time `json:"created_at" bson:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at" gorm:"autoUpdateTime"`
}

// NewArticle creates a new article with generated ID and timestamps
func NewArticle(title, content, author, status string) *Article {
	now := time.Now()
	return &Article{
		ID:        uuid.New().String(),
		Title:     title,
		Content:   content,
		Author:    author,
		Status:    status,
		Tags:      make([]string, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// IsPublished checks if the article is published
func (a *Article) IsPublished() bool {
	return a.Status == "published"
}

// Publish changes the article status to published
func (a *Article) Publish() {
	a.Status = "published"
	a.UpdatedAt = time.Now()
}

// Archive changes the article status to archived
func (a *Article) Archive() {
	a.Status = "archived"
	a.UpdatedAt = time.Now()
}

// Update updates article fields and timestamp
func (a *Article) Update(title, content, author string) {
	if title != "" {
		a.Title = title
	}
	if content != "" {
		a.Content = content
	}
	if author != "" {
		a.Author = author
	}
	a.UpdatedAt = time.Now()
}

// TableName returns the table name for GORM
func (Article) TableName() string {
	return "articles"
}
