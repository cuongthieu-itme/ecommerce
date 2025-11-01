package repository

import (
	"github.com/ecommerce/backend/domain"
	"gorm.io/gorm"
)

// CategoryRepository defines the interface for category data operations
type CategoryRepository interface {
	Create(category *domain.Category) error
	FindByID(id string, preload ...string) (*domain.Category, error)
	FindBySlug(slug string, preload ...string) (*domain.Category, error)
	Update(category *domain.Category) error
	Delete(id string) error
	List(offset, limit int, preload ...string) ([]domain.Category, int64, error)
	FindByParentID(parentID *string, offset, limit int) ([]domain.Category, int64, error)
}

// categoryRepository implements CategoryRepository
type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new category repository
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

// Create creates a new category
func (r *categoryRepository) Create(category *domain.Category) error {
	return r.db.Create(category).Error
}

// FindByID finds a category by ID with optional preloading
func (r *categoryRepository) FindByID(id string, preload ...string) (*domain.Category, error) {
	var category domain.Category
	query := r.db

	// Apply preloads
	for _, p := range preload {
		query = query.Preload(p)
	}

	err := query.Where("id = ?", id).First(&category).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrCategoryNotFound
		}
		return nil, err
	}
	return &category, nil
}

// FindBySlug finds a category by slug with optional preloading
func (r *categoryRepository) FindBySlug(slug string, preload ...string) (*domain.Category, error) {
	var category domain.Category
	query := r.db

	// Apply preloads
	for _, p := range preload {
		query = query.Preload(p)
	}

	err := query.Where("slug = ?", slug).First(&category).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrCategoryNotFound
		}
		return nil, err
	}
	return &category, nil
}

// Update updates a category
func (r *categoryRepository) Update(category *domain.Category) error {
	return r.db.Save(category).Error
}

// Delete deletes a category
func (r *categoryRepository) Delete(id string) error {
	return r.db.Delete(&domain.Category{}, "id = ?", id).Error
}

// List returns a list of categories with pagination
func (r *categoryRepository) List(offset, limit int, preload ...string) ([]domain.Category, int64, error) {
	var categories []domain.Category
	var total int64

	// Count total
	if err := r.db.Model(&domain.Category{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Build query with preloads
	query := r.db
	for _, p := range preload {
		query = query.Preload(p)
	}

	// Get paginated results
	err := query.Offset(offset).Limit(limit).Find(&categories).Error
	return categories, total, err
}

// FindByParentID returns categories by parent ID
func (r *categoryRepository) FindByParentID(parentID *string, offset, limit int) ([]domain.Category, int64, error) {
	var categories []domain.Category
	var total int64

	query := r.db.Model(&domain.Category{})
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := query.Offset(offset).Limit(limit).Find(&categories).Error
	return categories, total, err
}
