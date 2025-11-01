package dto

import (
	"time"

	"github.com/ecommerce/backend/domain"
)

// CategoryDTO represents category data transfer object
type CategoryDTO struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Slug        string       `json:"slug"`
	Description string       `json:"description"`
	ParentID    *string      `json:"parent_id"`
	Parent      *CategoryDTO `json:"parent,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// CreateCategoryRequest represents create category request
type CreateCategoryRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=255"`
	Slug        string  `json:"slug" validate:"required,min=2,max=255"`
	Description string  `json:"description"`
	ParentID    *string `json:"parent_id"`
}

// UpdateCategoryRequest represents update category request
type UpdateCategoryRequest struct {
	Name        string  `json:"name" validate:"omitempty,min=2,max=255"`
	Slug        string  `json:"slug" validate:"omitempty,min=2,max=255"`
	Description string  `json:"description"`
	ParentID    *string `json:"parent_id"`
}

// ToCategoryDTO converts domain.Category to CategoryDTO
func ToCategoryDTO(category *domain.Category) *CategoryDTO {
	if category == nil {
		return nil
	}
	return &CategoryDTO{
		ID:          category.ID,
		Name:        category.Name,
		Slug:        category.Slug,
		Description: category.Description,
		ParentID:    category.ParentID,
		Parent:      ToCategoryDTO(category.Parent),
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}
}

// ToCategoryDTOList converts slice of domain.Category to slice of CategoryDTO
func ToCategoryDTOList(categories []domain.Category) []CategoryDTO {
	dtos := make([]CategoryDTO, len(categories))
	for i, category := range categories {
		dtos[i] = *ToCategoryDTO(&category)
	}
	return dtos
}
