package entity

import "time"

// Article represents an article entity with validation rules
type Article struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	Title     string    `json:"title" bson:"title" validate:"required,min=3,max=200"`
	Content   string    `json:"content" bson:"content" validate:"required,min=10,max=10000"`
	Author    string    `json:"author" bson:"author" validate:"required,email"`
	Status    string    `json:"status" bson:"status" validate:"required,article_status"`
	Tags      []string  `json:"tags" bson:"tags" validate:"max=10,dive,min=2,max=30"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

// NewArticle creates a new Article instance
func NewArticle(title, content, author, status string) *Article {
	now := time.Now()
	return &Article{
		Title:     title,
		Content:   content,
		Author:    author,
		Status:    status,
		Tags:      []string{},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Update updates article fields
func (a *Article) Update(title, content, status string) {
	if title != "" {
		a.Title = title
	}
	if content != "" {
		a.Content = content
	}
	if status != "" {
		a.Status = status
	}
	a.UpdatedAt = time.Now()
}

// AddTag adds a tag to the article
func (a *Article) AddTag(tag string) {
	a.Tags = append(a.Tags, tag)
	a.UpdatedAt = time.Now()
}

// RemoveTag removes a tag from the article
func (a *Article) RemoveTag(tag string) {
	for i, t := range a.Tags {
		if t == tag {
			a.Tags = append(a.Tags[:i], a.Tags[i+1:]...)
			a.UpdatedAt = time.Now()
			break
		}
	}
}

// IsPublished checks if the article is published
func (a *Article) IsPublished() bool {
	return a.Status == "published"
}

// IsDraft checks if the article is a draft
func (a *Article) IsDraft() bool {
	return a.Status == "draft"
}

// IsArchived checks if the article is archived
func (a *Article) IsArchived() bool {
	return a.Status == "archived"
}
