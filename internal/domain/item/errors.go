package item

import "errors"

var (
	// ErrNotFound is returned when an item is not found
	ErrNotFound = errors.New("item not found")

	// ErrInvalidID is returned when the item ID is invalid
	ErrInvalidID = errors.New("invalid item ID")

	// ErrAlreadyExists is returned when trying to create an item that already exists
	ErrAlreadyExists = errors.New("item already exists")

	// ErrInvalidPrice is returned when the price is invalid
	ErrInvalidPrice = errors.New("invalid item price: must be non-negative")

	// ErrInvalidQuantity is returned when the quantity is invalid
	ErrInvalidQuantity = errors.New("invalid item quantity: must be non-negative")

	// ErrEmptyName is returned when the name is empty
	ErrEmptyName = errors.New("item name cannot be empty")

	// ErrDuplicateSKU is returned when trying to create an item with a duplicate SKU
	ErrDuplicateSKU = errors.New("item SKU already exists")
)
