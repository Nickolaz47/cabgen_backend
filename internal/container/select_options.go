package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/selectoptions"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
)

func BuildSelectOptionHandler(
	laboratoryRepo services.LaboratoryRepository,
	sequencerRepo services.SequencerRepository,
	healthServiceRepo services.HealthServiceRepository,
	originRepo services.OriginRepository,
	microorganismRepo services.MicroorganismRepository,
	sampleSourceRepo services.SampleSourceRepository,
) *selectoptions.SelectOptionsHandler {
	service := services.NewSelectOptionsService(
		laboratoryRepo,
		sequencerRepo,
		healthServiceRepo,
		originRepo,
		microorganismRepo,
		sampleSourceRepo,
	)
	return selectoptions.NewSelectOptionsHandler(service)
}
