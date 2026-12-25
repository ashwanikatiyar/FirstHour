package middleware

import (
	"log/slog"
	"net/http"
	"net/url"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/httpx"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/requestid"
)

// SignatureVerifier checks who signed a request.
type SignatureVerifier interface {
	Verify(address *url.URL, form url.Values, signature string) bool
}

// TwilioOnly refuses any request that Twilio did not sign. The address comes
// from publicURL and not from the request, because a sender controls its own
// Host header.
func TwilioOnly(log *slog.Logger, publicURL *url.URL, verifier SignatureVerifier) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, constants.WebhookMaxBytes)
			if err := r.ParseForm(); err != nil {
				refuse(w, r, apperror.Wrap(err, apperror.CodeInvalidInput, "This request could not be read."))
				return
			}
			signature := r.Header.Get(constants.HeaderTwilioSignature)
			for _, scheme := range signedSchemes(r, publicURL.Scheme) {
				address := *publicURL
				address.Scheme, address.Path, address.RawPath, address.RawQuery = scheme, r.URL.Path, r.URL.RawPath, r.URL.RawQuery
				if verifier.Verify(&address, r.PostForm, signature) {
					next.ServeHTTP(w, r)
					return
				}
			}
			log.WarnContext(r.Context(), "refused a request that Twilio did not sign", slog.String(constants.LogKeyPath, r.URL.Path))
			refuse(w, r, apperror.New(apperror.CodeForbidden, "This address only accepts requests from Twilio."))
		})
	}
}

// signedSchemes lists the schemes Twilio may have signed. A socket is opened
// with wss, so its address can be signed as either.
func signedSchemes(r *http.Request, scheme string) []string {
	if r.Header.Get(constants.HeaderUpgrade) == "" {
		return []string{scheme}
	}
	return []string{constants.SchemeSecureSocket, scheme}
}

func refuse(w http.ResponseWriter, r *http.Request, err error) {
	status, body := mapper.ErrorToResponse(err, requestid.From(r.Context()))
	_ = httpx.WriteJSON(w, status, body)
}
