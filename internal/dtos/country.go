package dtos

type CountryCreateInput struct {
	Code  string            `json:"code" binding:"required,len=3"`
	Names map[string]string `json:"names" binding:"required,min=3"`
}

type CountryUpdateInput struct {
	Code  *string           `json:"code,omitempty" binding:"omitempty,len=3"`
	Names map[string]string `json:"names,omitempty" binding:"omitempty,min=3"`
}
