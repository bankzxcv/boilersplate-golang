package dto

import "github.com/bankzxcv/streamproject/internal/domain/entity"

// CreateItemRequest represents the request to create an item
type CreateItemRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description string  `json:"description" validate:"max=500"`
	Price       float64 `json:"price" validate:"required,gte=0,lte=1000000"`
	Quantity    int     `json:"quantity" validate:"gte=0,lte=100000"`
	SKU         string  `json:"sku" validate:"omitempty,min=3,max=50"`
	Category    string  `json:"category" validate:"omitempty,min=2,max=50"`
	Status      string  `json:"status" validate:"required,oneof=active inactive"`
	ImageURL    string  `json:"image_url" validate:"omitempty,url"`
}

// UpdateItemRequest represents the request to update an item
type UpdateItemRequest struct {
	Name        *string  `json:"name,omitempty" validate:"omitempty,min=2,max=100"`
	Description *string  `json:"description,omitempty" validate:"omitempty,max=500"`
	Price       *float64 `json:"price,omitempty" validate:"omitempty,gte=0,lte=1000000"`
	Quantity    *int     `json:"quantity,omitempty" validate:"omitempty,gte=0,lte=100000"`
	SKU         *string  `json:"sku,omitempty" validate:"omitempty,min=3,max=50"`
	Category    *string  `json:"category,omitempty" validate:"omitempty,min=2,max=50"`
	Status      *string  `json:"status,omitempty" validate:"omitempty,oneof=active inactive discontinued"`
	ImageURL    *string  `json:"image_url,omitempty" validate:"omitempty,url"`
}

// ItemResponse represents the response for an item
type ItemResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	SKU         string  `json:"sku"`
	Category    string  `json:"category"`
	Status      string  `json:"status"`
	ImageURL    string  `json:"image_url"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// ItemListResponse represents a list of items
type ItemListResponse struct {
	Items    []ItemResponse `json:"items"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// ToEntity converts CreateItemRequest to Item entity
func (r *CreateItemRequest) ToEntity() *entity.Item {
	item := entity.NewItem(r.Name, r.Description, r.Price, r.Quantity, r.Status)
	item.SKU = r.SKU
	item.Category = r.Category
	item.ImageURL = r.ImageURL
	return item
}

// FromEntity converts Item entity to ItemResponse
func FromItemEntity(item *entity.Item) ItemResponse {
	return ItemResponse{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		Quantity:    item.Quantity,
		SKU:         item.SKU,
		Category:    item.Category,
		Status:      item.Status,
		ImageURL:    item.ImageURL,
		CreatedAt:   item.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   item.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// FromItemEntities converts a slice of Item entities to ItemListResponse
func FromItemEntities(items []*entity.Item, total, page, pageSize int) ItemListResponse {
	responses := make([]ItemResponse, len(items))
	for i, item := range items {
		responses[i] = FromItemEntity(item)
	}

	return ItemListResponse{
		Items:    responses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
}
