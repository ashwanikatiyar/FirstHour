package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/community"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/prompt"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/memory"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/sealer"
)

var errNeighborsNeedDatabase = errors.New("a community needs " + constants.EnvDatabaseURL + " in production, because neighbors must not be forgotten")

// neighborhood is everything needed to call real neighbors about a real person.
type neighborhood struct {
	enrollment *service.EnrollmentService
	neighbors  service.NeighborStore
}

// openCommunity prepares sign-ups, or returns nil if this server has no
// community.
func (a *App) openCommunity(store *memory.Store) (*neighborhood, error) {
	settings := a.cfg.Community
	if settings.File == "" {
		return nil, nil //nolint:nilnil // no community is a normal state
	}
	found, err := readCommunity(settings.File)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", constants.EnvCommunityFile, err)
	}
	key, err := sealer.New(settings.PhoneKey.Reveal())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", constants.EnvPhoneKey, err)
	}
	var neighbors service.NeighborStore = store
	switch {
	case a.db != nil:
		neighbors = postgres.NewNeighbors(a.db, key)
	case a.cfg.App.IsProduction():
		return nil, errNeighborsNeedDatabase
	}
	enrollment := service.NewEnrollmentService(a.log, found, prompt.ConsentVersion, neighbors, store)
	a.engine.React(constants.EventConsumerNeighbors, enrollment.Handle, event.TypeNeighborLeft)
	return &neighborhood{enrollment: enrollment, neighbors: neighbors}, nil
}

func readCommunity(path string) (domain.Community, error) {
	content, err := os.ReadFile(path) //nolint:gosec // the operator chooses the file
	if err != nil {
		return domain.Community{}, err
	}
	var file community.File
	if err := json.Unmarshal(content, &file); err != nil {
		return domain.Community{}, fmt.Errorf("read community: %w", err)
	}
	return mapper.CommunityFromFile(file)
}
