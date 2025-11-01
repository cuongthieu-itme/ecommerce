package domain

import (
	"time"

	"github.com/google/uuid"
)

// Category represents a product category
type Category struct {
	ID          string    `json:"id" gorm:"type:varchar(36);primaryKey"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Slug        string    `json:"slug" gorm:"type:varchar(255);uniqueIndex;not null"`
	Description string    `json:"description" gorm:"type:text"`
	ParentID    *string   `json:"parent_id" gorm:"type:varchar(36);index"`
	Parent      *Category `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName specifies the table name for GORM
func (Category) TableName() string {
	return "categories"
}

// BeforeCreate hook to generate UUID
func (c *Category) BeforeCreate() error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}
