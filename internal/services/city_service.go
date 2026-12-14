package services

import (
	"context"
	"encoding/json"
	"sync"

	_ "embed"
)

//go:embed data/brazil_cities.json
var brazilCitiesJSON []byte

var (
	brazilCities []string
	once         sync.Once
)

type CityService struct{}

func NewCityService() *CityService {
	return &CityService{}
}

func (s *CityService) FindAll(ctx context.Context) ([]string, error) {
	var err error

	once.Do(func() {
		if unmarshalErr := json.Unmarshal(brazilCitiesJSON,
			&brazilCities); unmarshalErr != nil {
			err = unmarshalErr
		}
	})

	if err != nil {
		return nil, err
	}

	return append([]string(nil), brazilCities...), nil
}
