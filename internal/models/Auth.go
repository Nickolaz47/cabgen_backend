package models

import (
	"net/http"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type UserToken struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	UserRole UserRole  `json:"user_role"`
	jwt.RegisteredClaims
}

type MeResponse struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	UserRole UserRole  `json:"user_role"`
}

type Cookies struct {
	AccessCookie  *http.Cookie
	RefreshCookie *http.Cookie
}
