package themes

import (
	_ "embed"
	"encoding/json"
)

//go:embed catalog.json
var catalogJSON []byte

type Theme struct {
	ID    string  `json:"id"`
	Light Palette `json:"light"`
	Dark  Palette `json:"dark"`
}

type Palette struct {
	PageBackground        string `json:"page"`
	CardBackground        string `json:"card"`
	OpenBackground        string `json:"open"`
	ActiveBackground      string `json:"active"`
	FocusedLinkBackground string `json:"focus_fill"`
	Text                  string `json:"text"`
	MutedText             string `json:"muted"`
	Link                  string `json:"link"`
	VisitedLink           string `json:"visited"`
	DecorativeBorder      string `json:"border"`
	FocusRing             string `json:"focus"`
	ActiveBorder          string `json:"selected"`
}

// Catalog returns the alternate themes. The default is the existing stylesheet.
func Catalog() ([]Theme, error) {
	var themes []Theme
	if err := json.Unmarshal(catalogJSON, &themes); err != nil {
		return nil, err
	}
	return themes, nil
}
