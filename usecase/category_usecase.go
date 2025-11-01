package usecase

import (
	"github.com/ecommerce/backend/domain"
	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/repository"
	"github.com/ecommerce/backend/utils"
)

// CategoryUsecase defines the interface for category use cases
type CategoryUsecase interface {
	Create(req *dto.CreateCategoryRequest) (*dto.CategoryDTO, error)
	GetByID(id string) (*dto.CategoryDTO, error)
	GetBySlug(slug string) (*dto.CategoryDTO, error)
	Update(id string, req *dto.UpdateCategoryRequest) (*dto.CategoryDTO, error)
	Delete(id string) error
	List(page, limit int) ([]dto.CategoryDTO, *utils.PaginationMeta, error)
}

// categoryUsecase implements CategoryUsecase
type categoryUsecase struct {
	categoryRepo repository.CategoryRepository
}

// NewCategoryUsecase creates a new category usecase
func NewCategoryUsecase(categoryRepo repository.CategoryRepository) CategoryUsecase {
	return &categoryUsecase{
		categoryRepo: categoryRepo,
	}
}

// Create creates a new category
func (u *categoryUsecase) Create(req *dto.CreateCategoryRequest) (*dto.CategoryDTO, error) {
	// Check if category with slug already exists
	existingCategory, _ := u.categoryRepo.FindBySlug(req.Slug)
	if existingCategory != nil {
		return nil, domain.ErrCategoryAlreadyExists
	}

	// If parent_id is provided, verify parent exists
	if req.ParentID != nil {
		_, err := u.categoryRepo.FindByID(*req.ParentID)
		if err != nil {
			return nil, domain.ErrCategoryNotFound
		}
	}

	category := &domain.Category{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		ParentID:    req.ParentID,
	}

	if err := u.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	// Fetch with relations
	category, err := u.categoryRepo.FindByID(category.ID, "Parent")
	if err != nil {
		return nil, err
	}

	return dto.ToCategoryDTO(category), nil
}

// GetByID gets a category by ID
func (u *categoryUsecase) GetByID(id string) (*dto.CategoryDTO, error) {
	category, err := u.categoryRepo.FindByID(id, "Parent")
	if err != nil {
		return nil, err
	}
	return dto.ToCategoryDTO(category), nil
}

// GetBySlug gets a category by slug
func (u *categoryUsecase) GetBySlug(slug string) (*dto.CategoryDTO, error) {
	category, err := u.categoryRepo.FindBySlug(slug, "Parent")
	if err != nil {
		return nil, err
	}
	return dto.ToCategoryDTO(category), nil
}

// Update updates a category
func (u *categoryUsecase) Update(id string, req *dto.UpdateCategoryRequest) (*dto.CategoryDTO, error) {
	category, err := u.categoryRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Name != "" {
		category.Name = req.Name
	}
	if req.Slug != "" {
		// Check if new slug is already taken by another category
		existingCategory, _ := u.categoryRepo.FindBySlug(req.Slug)
		if existingCategory != nil && existingCategory.ID != id {
			return nil, domain.ErrCategoryAlreadyExists
		}
		category.Slug = req.Slug
	}
	if req.Description != "" {
		category.Description = req.Description
	}
	if req.ParentID != nil {
		// Verify new parent exists
		_, err := u.categoryRepo.FindByID(*req.ParentID)
		if err != nil {
			return nil, err
		}
		category.ParentID = req.ParentID
	}

	if err := u.categoryRepo.Update(category); err != nil {
		return nil, err
	}

	// Fetch with relations
	category, err = u.categoryRepo.FindByID(category.ID, "Parent")
	if err != nil {
		return nil, err
	}

	return dto.ToCategoryDTO(category), nil
}

// Delete deletes a category
func (u *categoryUsecase) Delete(id string) error {
	// Check if category exists
	_, err := u.categoryRepo.FindByID(id)
	if err != nil {
		return err
	}

	return u.categoryRepo.Delete(id)
}

// List lists all categories with pagination
func (u *categoryUsecase) List(page, limit int) ([]dto.CategoryDTO, *utils.PaginationMeta, error) {
	offset := (page - 1) * limit
	categories, total, err := u.categoryRepo.List(offset, limit, "Parent")
	if err != nil {
		return nil, nil, err
	}

	return dto.ToCategoryDTOList(categories), utils.NewPaginationMeta(total, page, limit), nil
}
