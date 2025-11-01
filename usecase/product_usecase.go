package usecase

import (
	"github.com/ecommerce/backend/domain"
	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/repository"
	"github.com/ecommerce/backend/utils"
)

// ProductUsecase defines the interface for product use cases
type ProductUsecase interface {
	Create(req *dto.CreateProductRequest) (*dto.ProductDTO, error)
	GetByID(id string) (*dto.ProductDTO, error)
	GetBySlug(slug string) (*dto.ProductDTO, error)
	Update(id string, req *dto.UpdateProductRequest) (*dto.ProductDTO, error)
	Delete(id string) error
	List(page, limit int) ([]dto.ProductDTO, *utils.PaginationMeta, error)
	ListByCategory(categoryID string, page, limit int) ([]dto.ProductDTO, *utils.PaginationMeta, error)
}

// productUsecase implements ProductUsecase
type productUsecase struct {
	productRepo  repository.ProductRepository
	categoryRepo repository.CategoryRepository
}

// NewProductUsecase creates a new product usecase
func NewProductUsecase(productRepo repository.ProductRepository, categoryRepo repository.CategoryRepository) ProductUsecase {
	return &productUsecase{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
	}
}

// Create creates a new product
func (u *productUsecase) Create(req *dto.CreateProductRequest) (*dto.ProductDTO, error) {
	// Verify category exists
	_, err := u.categoryRepo.FindByID(req.CategoryID)
	if err != nil {
		return nil, err
	}

	// Check if product with slug already exists
	existingProduct, _ := u.productRepo.FindBySlug(req.Slug)
	if existingProduct != nil {
		return nil, domain.ErrProductAlreadyExists
	}

	product := &domain.Product{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
	}

	if err := u.productRepo.Create(product); err != nil {
		return nil, err
	}

	// Fetch with relations
	product, err = u.productRepo.FindByID(product.ID, "Category", "Images")
	if err != nil {
		return nil, err
	}

	return dto.ToProductDTO(product), nil
}

// GetByID gets a product by ID
func (u *productUsecase) GetByID(id string) (*dto.ProductDTO, error) {
	product, err := u.productRepo.FindByID(id, "Category", "Images")
	if err != nil {
		return nil, err
	}
	return dto.ToProductDTO(product), nil
}

// GetBySlug gets a product by slug
func (u *productUsecase) GetBySlug(slug string) (*dto.ProductDTO, error) {
	product, err := u.productRepo.FindBySlug(slug, "Category", "Images")
	if err != nil {
		return nil, err
	}
	return dto.ToProductDTO(product), nil
}

// Update updates a product
func (u *productUsecase) Update(id string, req *dto.UpdateProductRequest) (*dto.ProductDTO, error) {
	product, err := u.productRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Slug != "" {
		// Check if new slug is already taken by another product
		existingProduct, _ := u.productRepo.FindBySlug(req.Slug)
		if existingProduct != nil && existingProduct.ID != id {
			return nil, domain.ErrProductAlreadyExists
		}
		product.Slug = req.Slug
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if !req.Price.IsZero() {
		product.Price = req.Price
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}
	if req.CategoryID != "" {
		// Verify new category exists
		_, err := u.categoryRepo.FindByID(req.CategoryID)
		if err != nil {
			return nil, err
		}
		product.CategoryID = req.CategoryID
	}

	if err := u.productRepo.Update(product); err != nil {
		return nil, err
	}

	// Fetch with relations
	product, err = u.productRepo.FindByID(product.ID, "Category", "Images")
	if err != nil {
		return nil, err
	}

	return dto.ToProductDTO(product), nil
}

// Delete deletes a product
func (u *productUsecase) Delete(id string) error {
	// Check if product exists
	_, err := u.productRepo.FindByID(id)
	if err != nil {
		return err
	}

	return u.productRepo.Delete(id)
}

// List lists all products with pagination
func (u *productUsecase) List(page, limit int) ([]dto.ProductDTO, *utils.PaginationMeta, error) {
	offset := (page - 1) * limit
	products, total, err := u.productRepo.List(offset, limit, "Category", "Images")
	if err != nil {
		return nil, nil, err
	}

	return dto.ToProductDTOList(products), utils.NewPaginationMeta(total, page, limit), nil
}

// ListByCategory lists products by category with pagination
func (u *productUsecase) ListByCategory(categoryID string, page, limit int) ([]dto.ProductDTO, *utils.PaginationMeta, error) {
	// Verify category exists
	_, err := u.categoryRepo.FindByID(categoryID)
	if err != nil {
		return nil, nil, err
	}

	offset := (page - 1) * limit
	products, total, err := u.productRepo.FindByCategoryID(categoryID, offset, limit, "Category", "Images")
	if err != nil {
		return nil, nil, err
	}

	return dto.ToProductDTOList(products), utils.NewPaginationMeta(total, page, limit), nil
}
