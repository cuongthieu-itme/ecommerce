package dto

import (
	"time"

	"github.com/ecommerce/backend/domain"
	"github.com/shopspring/decimal"
)

// ProductDTO represents product data transfer object
type ProductDTO struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Slug        string            `json:"slug"`
	Description string            `json:"description"`
	Price       decimal.Decimal   `json:"price"`
	Stock       int               `json:"stock"`
	CategoryID  string            `json:"category_id"`
	Category    *CategoryDTO      `json:"category,omitempty"`
	Images      []ProductImageDTO `json:"images,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// ProductImageDTO represents product image data transfer object
type ProductImageDTO struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	URL       string    `json:"url"`
	IsPrimary bool      `json:"is_primary"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateProductRequest represents create product request
type CreateProductRequest struct {
	Name        string          `json:"name" validate:"required,min=2,max=255"`
	Slug        string          `json:"slug" validate:"required,min=2,max=255"`
	Description string          `json:"description"`
	Price       decimal.Decimal `json:"price" validate:"required,gt=0"`
	Stock       int             `json:"stock" validate:"required,gte=0"`
	CategoryID  string          `json:"category_id" validate:"required"`
}

// UpdateProductRequest represents update product request
type UpdateProductRequest struct {
	Name        string          `json:"name" validate:"omitempty,min=2,max=255"`
	Slug        string          `json:"slug" validate:"omitempty,min=2,max=255"`
	Description string          `json:"description"`
	Price       decimal.Decimal `json:"price" validate:"omitempty,gt=0"`
	Stock       *int            `json:"stock" validate:"omitempty,gte=0"`
	CategoryID  string          `json:"category_id" validate:"omitempty"`
}

// ToProductDTO converts domain.Product to ProductDTO
func ToProductDTO(product *domain.Product) *ProductDTO {
	if product == nil {
		return nil
	}

	dto := &ProductDTO{
		ID:          product.ID,
		Name:        product.Name,
		Slug:        product.Slug,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		CategoryID:  product.CategoryID,
		Category:    ToCategoryDTO(product.Category),
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}

	if product.Images != nil {
		dto.Images = ToProductImageDTOList(product.Images)
	}

	return dto
}

// ToProductDTOList converts slice of domain.Product to slice of ProductDTO
func ToProductDTOList(products []domain.Product) []ProductDTO {
	dtos := make([]ProductDTO, len(products))
	for i, product := range products {
		dtos[i] = *ToProductDTO(&product)
	}
	return dtos
}

// ToProductImageDTO converts domain.ProductImage to ProductImageDTO
func ToProductImageDTO(image *domain.ProductImage) *ProductImageDTO {
	if image == nil {
		return nil
	}
	return &ProductImageDTO{
		ID:        image.ID,
		ProductID: image.ProductID,
		URL:       image.URL,
		IsPrimary: image.IsPrimary,
		SortOrder: image.SortOrder,
		CreatedAt: image.CreatedAt,
	}
}

// ToProductImageDTOList converts slice of domain.ProductImage to slice of ProductImageDTO
func ToProductImageDTOList(images []domain.ProductImage) []ProductImageDTO {
	dtos := make([]ProductImageDTO, len(images))
	for i, image := range images {
		dtos[i] = *ToProductImageDTO(&image)
	}
	return dtos
}
