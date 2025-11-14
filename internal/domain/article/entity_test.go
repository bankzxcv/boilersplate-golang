package article

import (
	"testing"
)

func TestNewArticle(t *testing.T) {
	title := "Test Article"
	content := "This is test content"
	author := "Test Author"
	status := "draft"

	art := NewArticle(title, content, author, status)

	if art == nil {
		t.Fatal("Expected article, got nil")
	}

	if art.ID == "" {
		t.Error("Expected ID to be generated")
	}

	if art.Title != title {
		t.Errorf("Expected title %s, got %s", title, art.Title)
	}

	if art.Content != content {
		t.Errorf("Expected content %s, got %s", content, art.Content)
	}

	if art.Author != author {
		t.Errorf("Expected author %s, got %s", author, art.Author)
	}

	if art.Status != status {
		t.Errorf("Expected status %s, got %s", status, art.Status)
	}

	if art.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	if art.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}
}

func TestArticle_IsPublished(t *testing.T) {
	art := NewArticle("Test", "Content", "Author", "published")

	if !art.IsPublished() {
		t.Error("Expected article to be published")
	}

	art.Status = "draft"
	if art.IsPublished() {
		t.Error("Expected article not to be published")
	}
}

func TestArticle_Publish(t *testing.T) {
	art := NewArticle("Test", "Content", "Author", "draft")

	originalUpdatedAt := art.UpdatedAt
	art.Publish()

	if art.Status != "published" {
		t.Errorf("Expected status to be published, got %s", art.Status)
	}

	if !art.UpdatedAt.After(originalUpdatedAt) {
		t.Error("Expected UpdatedAt to be updated")
	}
}

func TestArticle_Archive(t *testing.T) {
	art := NewArticle("Test", "Content", "Author", "published")

	originalUpdatedAt := art.UpdatedAt
	art.Archive()

	if art.Status != "archived" {
		t.Errorf("Expected status to be archived, got %s", art.Status)
	}

	if !art.UpdatedAt.After(originalUpdatedAt) {
		t.Error("Expected UpdatedAt to be updated")
	}
}

func TestArticle_Update(t *testing.T) {
	art := NewArticle("Test", "Content", "Author", "draft")

	newTitle := "Updated Title"
	newContent := "Updated Content"
	newAuthor := "Updated Author"

	originalUpdatedAt := art.UpdatedAt
	art.Update(newTitle, newContent, newAuthor)

	if art.Title != newTitle {
		t.Errorf("Expected title %s, got %s", newTitle, art.Title)
	}

	if art.Content != newContent {
		t.Errorf("Expected content %s, got %s", newContent, art.Content)
	}

	if art.Author != newAuthor {
		t.Errorf("Expected author %s, got %s", newAuthor, art.Author)
	}

	if !art.UpdatedAt.After(originalUpdatedAt) {
		t.Error("Expected UpdatedAt to be updated")
	}
}

func TestArticle_TableName(t *testing.T) {
	art := Article{}
	tableName := art.TableName()

	if tableName != "articles" {
		t.Errorf("Expected table name 'articles', got %s", tableName)
	}
}
