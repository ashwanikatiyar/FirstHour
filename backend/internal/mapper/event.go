package mapper

import (
	"fmt"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	dto "github.com/ashwanikatiyar/FirstHour/backend/internal/dto/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
)

// EventToDTO converts an event for storage and for the live map.
func EventToDTO(e event.Event) (dto.Envelope, error) {
	payload, err := payloadToDTO(e.Payload)
	if err != nil {
		return dto.Envelope{}, err
	}
	return dto.Envelope{
		Version:    constants.EventVersion,
		Sequence:   e.Sequence,
		Type:       string(e.Payload.EventType()),
		SearchID:   string(e.SearchID),
		OccurredAt: e.OccurredAt.UTC(),
		Payload:    payload,
	}, nil
}

func payloadToDTO(payload event.Payload) (any, error) {
	switch p := payload.(type) {
	case event.SearchStarted:
		started := searchToDTO(p.Search)
		started.Found, started.Resumed = p.Search.Found, p.Resumed
		return started, nil
	case event.VoiceChanged:
		return dto.Voice{CallID: string(p.CallID), Speaker: string(p.Speaker)}, nil
	case event.LineSpoken:
		line := dto.Line{CallID: string(p.CallID), ByAgent: p.ByAgent, Text: p.Text, Translation: p.Translation}
		if p.Language != domain.English {
			line.Language = string(p.Language)
		}
		return line, nil
	case event.CallStarted:
		call := dto.CallStarted{CallID: string(p.CallID), Name: p.Caller.Name, Simulated: p.Caller.Simulated}
		if p.Caller.Position != nil {
			position := pointToDTO(*p.Caller.Position)
			call.Position = &position
		}
		return call, nil
	case event.CallEnded:
		return dto.Call{CallID: string(p.CallID)}, nil
	case event.SearcherAvailable:
		return dto.Searcher{CallID: string(p.Searcher.CallID), Position: pointToDTO(p.Searcher.Position)}, nil
	case event.SightingReported:
		return sightingToDTO(p.Sighting, nil), nil
	case event.SightingScored:
		return sightingToDTO(p.Sighting, &p.Assessment), nil
	case event.PlaceEmpty:
		return dto.PlaceEmpty{CallID: string(p.CallID), Place: placeToDTO(p.Redirect.Place, p.Redirect.Point), News: string(p.Redirect.News)}, nil
	case event.SightingNotFound:
		return dto.NotFound{ID: string(p.Sighting.ID), CallID: string(p.Sighting.CallID), By: string(p.By), Place: placeToDTO(p.Sighting.Place, p.Sighting.Point)}, nil
	case event.RedirectOrdered:
		return redirectToDTO(p.Redirect), nil
	case event.RedirectSpoken:
		redirect := redirectToDTO(p.Redirect)
		redirect.WaitedMS = p.StartedAt.Sub(p.Redirect.OrderedAt).Milliseconds()
		return redirect, nil
	case event.RedirectUndelivered:
		redirect := redirectToDTO(p.Redirect)
		redirect.Reason = string(p.Reason)
		return redirect, nil
	case event.FamilyJoined:
		return dto.Family{CallID: string(p.CallID), Name: p.Name}, nil
	case event.NeighborLeft, event.SearchClosed: // who left is nobody's business
		return dto.Empty{}, nil
	}
	return nil, fmt.Errorf("event %q has no public form", payload.EventType())
}

func searchToDTO(search domain.Search) dto.SearchStarted {
	landmarks := make([]dto.Landmark, 0, len(search.Landmarks))
	for _, l := range search.Landmarks {
		landmarks = append(landmarks, dto.Landmark{ID: string(l.ID), Place: placeToDTO(l.Name, l.Point)})
	}
	return dto.SearchStarted{
		Name: search.Subject.Name, Appearance: search.Subject.Appearance, IsDrill: search.IsDrill,
		LastSeen:   placeToDTO(search.LastTrusted.Place, search.LastTrusted.Point),
		LastSeenAt: search.LastTrusted.At.UTC(), Landmarks: landmarks,
	}
}

func sightingToDTO(s domain.Sighting, assessment *domain.Assessment) dto.Sighting {
	sighting := dto.Sighting{
		ID: string(s.ID), CallID: string(s.CallID), Place: placeToDTO(s.Place, s.Point),
		SeenAt: s.SeenAt.UTC(), Direction: s.Direction,
	}
	if assessment != nil {
		score := dto.Score{Score: assessment.Score, Verdict: string(assessment.Verdict), Reasons: []dto.Reason{}}
		for _, reason := range assessment.Reasons {
			score.Reasons = append(score.Reasons, dto.Reason{Code: string(reason.Code), Points: reason.Points})
		}
		sighting.Assessment = &score
	}
	return sighting
}

func redirectToDTO(r domain.Redirect) dto.Redirect {
	return dto.Redirect{
		ID: string(r.ID), SightingID: string(r.SightingID), CallID: string(r.CallID),
		Place: placeToDTO(r.Place, r.Point), News: string(r.News),
	}
}

func placeToDTO(name string, point domain.Point) dto.Place {
	return dto.Place{Name: name, Point: pointToDTO(point)}
}

func pointToDTO(point domain.Point) dto.Point {
	return dto.Point{Latitude: point.Latitude, Longitude: point.Longitude}
}
