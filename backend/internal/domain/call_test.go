package domain_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

func TestPhoneNumberNeverPrintsItself(t *testing.T) {
	number, ok := domain.ParsePhoneNumber("+18165550123")
	if !ok || number.E164() != "+18165550123" {
		t.Fatalf("a valid number was refused: %v", ok)
	}
	var log bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&log, nil))
	logger.Info("call", slog.Any("to", number), slog.Any("list", []domain.PhoneNumber{number}))
	encoded, err := json.Marshal(map[string]any{"to": number})
	if err != nil {
		t.Fatal(err)
	}
	for _, printed := range []string{fmt.Sprintf("%v %+v %#v %s", number, number, number, number), log.String(), string(encoded)} {
		if strings.Contains(printed, "816555") {
			t.Errorf("the number leaked: %s", printed)
		}
	}
}

func TestParsePhoneNumberRefusesOtherForms(t *testing.T) {
	for _, text := range []string{"", "911", "+911", "8165550123", "+1 816 555 0123", "+0123456789", "+18165550123;"} {
		if _, ok := domain.ParsePhoneNumber(text); ok {
			t.Errorf("%q was accepted", text)
		}
	}
}
