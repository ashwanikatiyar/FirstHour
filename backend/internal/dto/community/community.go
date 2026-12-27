// Package community defines the file that describes a real community. It is
// written by hand and holds personal data, so it never belongs in git.
package community

type (
	// File is the whole file.
	File struct {
		Name   string   `json:"name"`
		Places []Place  `json:"places"`
		People []Person `json:"people"`
	}

	// Place is somewhere everybody nearby knows.
	Place struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		Latitude  float64 `json:"lat"`
		Longitude float64 `json:"lng"`
		// Names are what it is called in other languages, such as "es".
		Names map[string]string `json:"names,omitempty"`
	}

	// Person may go missing. ID is what the family types to start a search.
	Person struct {
		ID string `json:"id"`
		Description
		// Descriptions hold the same in other languages.
		Descriptions map[string]Description `json:"descriptions,omitempty"`
		// UsualPlaces are the IDs of places they often go to.
		UsualPlaces []string `json:"usual_places"`
		Family      Family   `json:"family"`
		// PassphraseHash is made with: make passphrase
		PassphraseHash string `json:"passphrase_hash"`
	}

	// Description is how a neighbor would see the person.
	Description struct {
		Name string `json:"name"`
		// Looks never changes from day to day, such as "white hair".
		Looks string `json:"looks"`
		// Calming says in a sentence or two what puts them at ease.
		Calming string `json:"calming"`
	}

	// Family is who gets connected with the finder.
	Family struct {
		Name  string `json:"name"`
		Phone string `json:"phone"`
	}
)
