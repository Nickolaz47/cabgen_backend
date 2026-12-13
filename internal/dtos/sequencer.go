package dtos

type SequencerCreateInput struct {
	Model    string `json:"model" binding:"required,min=3,max=255"`
	Brand    string `json:"brand" binding:"required,min=3,max=255"`
	IsActive bool   `json:"is_active"`
}

type SequencerUpdateInput struct {
	Model    *string `json:"model,omitempty" binding:"omitempty,min=3,max=255"`
	Brand    *string `json:"brand,omitempty" binding:"omitempty,min=3,max=255"`
	IsActive *bool   `json:"is_active,omitempty" binding:"omitempty"`
}
