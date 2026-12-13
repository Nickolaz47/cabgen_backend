package services

import "github.com/CABGenOrg/cabgen_backend/internal/validations"

const ListPageLimit = validations.ListPageLimit

func TotalPages(total int64) int {
	return int((total + int64(ListPageLimit) - 1) / int64(ListPageLimit))
}
