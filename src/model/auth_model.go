package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Auth struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	
	// TODO: Add your model fields here
	// Example:
	// Name        string `gorm:"type:varchar(255);not null" json:"name"`
	// Description string `gorm:"type:text" json:"description"`
}

// TableName specifies the table name for GORM
func (Auth) TableName() string {
	return "Auth_LOWERs"
}

// BeforeCreate hook to generate UUID
func (m *Auth) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

// CreateAuthRequest represents the request to create a Auth_LOWER
type CreateAuthRequest struct {
	// TODO: Add request fields
	// Example:
	// Name        string `json:"name" validate:"required"`
	// Description string `json:"description"`
}

// UpdateAuthRequest represents the request to update a Auth_LOWER
type UpdateAuthRequest struct {
	// TODO: Add request fields
	// Example:
	// Name        *string `json:"name,omitempty"`
	// Description *string `json:"description,omitempty"`
}

// AuthResponse represents the response for a Auth_LOWER
type AuthResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	
	// TODO: Add response fields
	// Example:
	// Name        string `json:"name"`
	// Description string `json:"description"`
}
