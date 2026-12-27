package request

// CreateNeighbor asks to join a community. It holds no phone number: that comes
// from the call that confirms it.
type CreateNeighbor struct {
	// Near is the ID of the place closest to their home.
	Near     string `json:"near"`
	Language string `json:"language"`
	// AgreedTo is the version of the consent text they accepted.
	AgreedTo string `json:"agreed_to"`
}
