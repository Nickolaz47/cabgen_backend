package dtos

type RequestEmailUpdateInput struct {
	NewEmail        string `json:"new_email" binding:"required,email"`
	ConfirmNewEmail string `json:"confirm_new_email" binding:"required,eqfield=NewEmail"`
}

type ConfirmEmailUpdateInput struct {
	Token string `json:"token" binding:"required"`
}
