package mapper

import (
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/request"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
)

// CastFromDTO reads and checks who should be simulated.
func CastFromDTO(body request.CreateDrill) (domain.Cast, error) {
	cast := domain.Cast(body.Cast)
	if !cast.Valid() {
		return "", apperror.Invalid("This drill could not be started.",
			apperror.Field{Name: "cast", Reason: "must be everyone, helpers or nobody"})
	}
	return cast, nil
}

// DrillToDTO describes a new drill to the person who started it.
func DrillToDTO(drill domain.Drill, viewToken string) response.Drill {
	return response.Drill{
		SearchID: string(drill.SearchID), Code: drill.Code, Cast: string(drill.Cast),
		ViewToken: viewToken, OpenUntil: drill.OpenUntil.UTC(),
	}
}
