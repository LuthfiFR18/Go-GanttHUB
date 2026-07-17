package models

import "gorm.io/gorm"

type ProjectWorkspace struct {
	gorm.Model

	ERPProjectID string `gorm:"uniqueIndex;not null"`

	CoverImage string
	CoverImageData        []byte `gorm:"type:bytea"`
	CoverImageContentType string

	Description string

	Color string

	Favorite bool
}
