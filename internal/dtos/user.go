package dtos

import "github.com/CABGenOrg/cabgen_backend/internal/models"

type UserRegisterInput struct {
	Name            string  `json:"name" binding:"required,min=3,max=100"`
	Username        string  `json:"username" binding:"required,min=3,max=100"`
	Email           string  `json:"email" binding:"required,email"`
	ConfirmEmail    string  `json:"confirm_email" binding:"required,eqfield=Email"`
	Password        string  `json:"password" binding:"required,min=8,max=32"`
	ConfirmPassword string  `json:"confirm_password" binding:"required,eqfield=Password"`
	CountryCode     string  `json:"country_code" binding:"required,len=3"`
	IsPartOfNetwork *bool   `json:"is_part_of_network" binding:"required"`
	Interest        *string `json:"interest,omitempty" binding:"omitempty,max=255"`
	Role            *string `json:"role,omitempty" binding:"omitempty,max=255"`
	Institution     *string `json:"institution,omitempty" binding:"omitempty,max=255"`
}

type UserUpdateInput struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,min=3,max=100"`
	Username    *string `json:"username,omitempty" binding:"omitempty,min=3,max=100"`
	CountryCode *string `json:"country_code,omitempty" binding:"omitempty,len=3"`
	Language    *string `json:"language,omitempty"`

	Interest    *string `json:"interest,omitempty" binding:"omitempty,max=255"`
	Role        *string `json:"role,omitempty" binding:"omitempty,max=255"`
	Institution *string `json:"institution,omitempty" binding:"omitempty,max=255"`
}

type AdminUserCreateInput struct {
	Name            string          `json:"name" binding:"required,min=3,max=100"`
	Username        string          `json:"username" binding:"required,min=3,max=100"`
	Email           string          `json:"email" binding:"required,email"`
	Password        string          `json:"password" binding:"required,min=8,max=32"`
	CountryCode     string          `json:"country_code" binding:"required,len=3"`
	UserRole        models.UserRole `json:"user_role" binding:"required"`
	IsActive        bool            `json:"is_active"`
	IsPartOfNetwork *bool           `json:"is_part_of_network" binding:"required"`
	Interest        *string         `json:"interest,omitempty" binding:"omitempty,max=255"`
	Role            *string         `json:"role,omitempty" binding:"omitempty,max=255"`
	Institution     *string         `json:"institution,omitempty" binding:"omitempty,max=255"`
}

type AdminUserUpdateInput struct {
	Name            *string          `json:"name,omitempty" binding:"omitempty,min=3,max=100"`
	Username        *string          `json:"username,omitempty" binding:"omitempty,min=3,max=100"`
	Email           *string          `json:"email,omitempty" binding:"omitempty,email"`
	Password        *string          `json:"password,omitempty" binding:"omitempty,min=8,max=32"`
	CountryCode     *string          `json:"country_code,omitempty" binding:"omitempty,len=3"`
	Language        *string          `json:"language,omitempty"`
	UserRole        *models.UserRole `json:"user_role,omitempty"`
	IsActive        *bool            `json:"is_active,omitempty"`
	IsPartOfNetwork *bool            `json:"is_part_of_network,omitempty"`
	Interest        *string          `json:"interest,omitempty" binding:"omitempty,max=255"`
	Role            *string          `json:"role,omitempty" binding:"omitempty,max=255"`
	Institution     *string          `json:"institution,omitempty" binding:"omitempty,max=255"`
}

type AdminUserFilter struct {
	Input    string          `form:"input"`
	UserRole models.UserRole `form:"userRole"`
	Active   *bool           `form:"active"`
}

type UpdatePasswordInput struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=32"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword"`
}
