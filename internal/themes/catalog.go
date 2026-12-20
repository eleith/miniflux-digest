package themes

import (
	_ "embed"
	"encoding/json"
)

const DefaultID = "default"

//go:embed catalog.json
var catalogJSON []byte

type Theme struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Light       Palette `json:"light"`
	Dark        Palette `json:"dark"`
}

type Palette struct {
	PageBackground        string `json:"page"`
	CardBackground        string `json:"card"`
	ActiveBackground      string `json:"active_background"`
	InteractionBackground string `json:"interaction_background"`
	Text                  string `json:"text"`
	MutedText             string `json:"muted"`
	Link                  string `json:"link"`
	VisitedLink           string `json:"visited"`
	DecorativeBorder      string `json:"border"`
	FocusRing             string `json:"focus"`
	ActiveBorder          string `json:"active_border"`
}

// Catalog returns the alternate themes. The built-in default gets its palettes from CSS.
func Catalog() ([]Theme, error) {
	var themes []Theme
	if err := json.Unmarshal(catalogJSON, &themes); err != nil {
		return nil, err
	}
	return themes, nil
}

// IDs lists all theme IDs, including the built-in default.
func IDs() ([]string, error) {
	catalog, err := Catalog()
	if err != nil {
		return nil, err
	}
	ids := make([]string, 1, len(catalog)+1)
	ids[0] = DefaultID
	for _, theme := range catalog {
		ids = append(ids, theme.ID)
	}
	return ids, nil
}
