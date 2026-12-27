package mapper_test

import (
	"strings"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/community"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
)

func TestACommunityFileReportsEveryProblemWithoutNumbers(t *testing.T) {
	_, err := mapper.CommunityFromFile(community.File{
		Places: []community.Place{{ID: "park", Name: "the park", Latitude: 39, Longitude: -94}, {ID: "park", Name: "again"}, {ID: "moon", Name: "the moon", Latitude: 200, Names: map[string]string{"xx": "?"}}},
		People: []community.Person{{ID: "ann", UsualPlaces: []string{"lake"}, Family: community.Family{Name: "Bo", Phone: "816-555-0123"}, PassphraseHash: "secret words"}},
	})
	if err == nil {
		t.Fatal("a broken file was accepted")
	}
	for _, want := range []string{"needs a name", `"park"`, `"moon" is not on the map`, `"xx"`, `"lake"`, "phone number", "looks", "passphrase_hash"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the report does not mention %s", want)
		}
	}
	for _, private := range []string{"816-555", "secret words"} {
		if strings.Contains(err.Error(), private) {
			t.Errorf("the report gives away %q", private)
		}
	}
}
