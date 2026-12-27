package mapper

import (
	"errors"
	"fmt"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/community"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/request"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/passphrase"
)

// CommunityFromFile checks a community file and reports every problem at once. It
// names people by their ID and never repeats a phone number.
func CommunityFromFile(file community.File) (domain.Community, error) {
	var problems []error
	report := func(format string, values ...any) { problems = append(problems, fmt.Errorf(format, values...)) }

	found := domain.Community{Name: file.Name}
	if file.Name == "" {
		report("the community needs a name")
	}
	if len(file.Places) == 0 {
		report("the community needs at least one place")
	}
	for _, place := range file.Places {
		if _, twice := found.Place(domain.LandmarkID(place.ID)); twice || place.ID == "" || place.Name == "" {
			report("place %q needs a name and an id of its own", place.ID)
		}
		point := domain.Point{Latitude: place.Latitude, Longitude: place.Longitude}
		if point.Validate() != nil {
			report("place %q is not on the map", place.ID)
		}
		landmark := domain.Landmark{ID: domain.LandmarkID(place.ID), Name: place.Name, Point: point, Translations: make(map[domain.Language]string)}
		for tag, name := range place.Names {
			language, known := domain.ParseLanguage(tag)
			if !known {
				report("place %q has a name in %q, which the agent does not speak", place.ID, tag)
			}
			landmark.Translations[language] = name
		}
		found.Places = append(found.Places, landmark)
	}
	for _, person := range file.People {
		profile, issues := profileFromFile(person, found)
		if _, twice := found.Profile(profile.ID); twice {
			report("two people have the id %q", person.ID)
		}
		found.Profiles, problems = append(found.Profiles, profile), append(problems, issues...)
	}
	if err := errors.Join(problems...); err != nil {
		return domain.Community{}, err
	}
	return found, nil
}

func profileFromFile(person community.Person, in domain.Community) (domain.Profile, []error) {
	var problems []error
	report := func(format string, values ...any) {
		problems = append(problems, fmt.Errorf("person %q "+format, append([]any{person.ID}, values...)...))
	}
	phone, valid := domain.ParsePhoneNumber(person.Family.Phone)
	if !valid || person.Family.Name == "" {
		report("needs a family contact with a phone number such as +18165550123")
	}
	if person.ID == "" || person.Name == "" || person.Looks == "" {
		report("needs an id, a name and looks")
	}
	if !passphrase.Valid(person.PassphraseHash) {
		report("needs a passphrase_hash made with: make passphrase")
	}
	profile := domain.Profile{
		ID: domain.ProfileID(person.ID), Subject: subjectFromFile(person.Description), Passphrase: person.PassphraseHash,
		Family: domain.Relative{Name: person.Family.Name, Phone: phone},
	}
	profile.Subject.Translations = make(map[domain.Language]domain.Subject)
	for tag, description := range person.Descriptions {
		language, known := domain.ParseLanguage(tag)
		if !known || description.Name == "" || description.Looks == "" {
			report("has an incomplete description in %q", tag)
		}
		profile.Subject.Translations[language] = subjectFromFile(description)
	}
	for _, id := range person.UsualPlaces {
		if _, known := in.Place(domain.LandmarkID(id)); !known {
			report("goes to %q, which is not one of the places", id)
		}
		profile.Usual = append(profile.Usual, domain.LandmarkID(id))
	}
	return profile, problems
}

func subjectFromFile(description community.Description) domain.Subject {
	return domain.Subject{Name: description.Name, Appearance: description.Looks, Calming: description.Calming}
}

// CommunityToDTO describes a community to somebody who wants to join. It says
// nothing about the people it looks after.
func CommunityToDTO(community domain.Community, consent response.Consent) response.Community {
	body := response.Community{Name: community.Name, Consent: consent, Places: []response.Place{}, Languages: []string{}}
	for _, place := range community.Places {
		body.Places = append(body.Places, response.Place{ID: string(place.ID), Name: place.Name})
	}
	for _, language := range domain.Languages() {
		body.Languages = append(body.Languages, string(language))
	}
	return body
}

// SignUpFromDTO reads what a neighbor chose. The service checks it.
func SignUpFromDTO(body request.CreateNeighbor) domain.SignUp {
	return domain.SignUp{
		Language: domain.Language(body.Language), Near: domain.LandmarkID(body.Near),
		Consent: domain.Consent{Version: body.AgreedTo},
	}
}

// SignUpToDTO tells a neighbor how to confirm.
func SignUpToDTO(signUp domain.SignUp, number string) response.SignUp {
	return response.SignUp{Code: signUp.Code, Number: number, OpenUntil: signUp.OpenUntil.UTC()}
}

// SearchRequestFromDTO reads what a family entered. The service checks it.
func SearchRequestFromDTO(body request.StartSearch) domain.SearchRequest {
	return domain.SearchRequest{
		Profile: domain.ProfileID(body.Person), Passphrase: body.Passphrase, Wearing: body.Wearing,
		LastSeen: domain.LandmarkID(body.LastSeen), Ago: time.Duration(body.MinutesAgo) * time.Minute,
	}
}

// SearchToDTO tells a family how to watch their search.
func SearchToDTO(search domain.Search, viewToken string) response.Search {
	return response.Search{SearchID: string(search.ID), ViewToken: viewToken}
}
