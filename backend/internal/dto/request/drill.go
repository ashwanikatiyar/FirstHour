// Package request defines the bodies of API requests.
package request

// CreateDrill starts a practice search.
type CreateDrill struct {
	// Cast says who is simulated: everyone, helpers or nobody.
	Cast string `json:"cast"`
}
