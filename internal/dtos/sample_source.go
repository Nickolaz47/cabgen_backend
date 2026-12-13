package dtos

type SampleSourceCreateInput struct {
	Names    map[string]string `json:"names" binding:"required,min=3"`
	Groups   map[string]string `json:"groups" binding:"required,min=3"`
	IsActive bool              `json:"is_active"`
}

type SampleSourceUpdateInput struct {
	Names    map[string]string `json:"names,omitempty" binding:"omitempty,min=3"`
	Groups   map[string]string `json:"groups,omitempty" binding:"omitempty,min=3"`
	IsActive *bool             `json:"is_active,omitempty" binding:"omitempty"`
}
