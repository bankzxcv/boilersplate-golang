package article

import "errors"

var (
	// ErrNotFound is returned when an article is not found
	ErrNotFound = errors.New("article not found")

	// ErrInvalidID is returned when the article ID is invalid
	ErrInvalidID = errors.New("invalid article ID")

	// ErrAlreadyExists is returned when trying to create an article that already exists
	ErrAlreadyExists = errors.New("article already exists")

	// ErrInvalidStatus is returned when the status is invalid
	ErrInvalidStatus = errors.New("invalid article status")

	// ErrEmptyTitle is returned when the title is empty
	ErrEmptyTitle = errors.New("article title cannot be empty")

	// ErrEmptyContent is returned when the content is empty
	ErrEmptyContent = errors.New("article content cannot be empty")

	// ErrEmptyAuthor is returned when the author is empty
	ErrEmptyAuthor = errors.New("article author cannot be empty")
)
