package mapper_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
)

func TestErrorToResponse(t *testing.T) {
	secret := errors.New("password=hunter2")
	tests := map[string]struct {
		err         error
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		"typed":         {apperror.New(apperror.CodeNotFound, "No such search."), http.StatusNotFound, "NOT_FOUND", "No such search."},
		"wrapped typed": {fmt.Errorf("handling: %w", apperror.Wrap(secret, apperror.CodeUnavailable, "Try later.")), http.StatusServiceUnavailable, "UNAVAILABLE", "Try later."},
		"unexpected":    {secret, http.StatusInternalServerError, "INTERNAL", "Something went wrong. Please try again."},
		"internal":      {apperror.Wrap(secret, apperror.CodeInternal, "query failed on table calls"), http.StatusInternalServerError, "INTERNAL", "Something went wrong. Please try again."},
		"unknown code":  {apperror.New("NEW_CODE", "detail"), http.StatusInternalServerError, "INTERNAL", "Something went wrong. Please try again."},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, body := mapper.ErrorToResponse(tt.err, "req_1")
			if status != tt.wantStatus || body.Error.Code != tt.wantCode || body.Error.Message != tt.wantMessage {
				t.Errorf("got %d %+v", status, body.Error)
			}
			if strings.Contains(fmt.Sprint(body), "hunter2") {
				t.Error("the private cause leaked into the response")
			}
		})
	}
}

func TestErrorToResponseListsFields(t *testing.T) {
	_, body := mapper.ErrorToResponse(apperror.Invalid("Check the form.", apperror.Field{Name: "phone", Reason: "is required"}), "req_1")
	if len(body.Error.Fields) != 1 || body.Error.Fields[0].Name != "phone" {
		t.Errorf("fields = %+v", body.Error.Fields)
	}
}
