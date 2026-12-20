package config

import (
	"encoding/json"
	"os"
	"testing"

	"miniflux-digest/internal/themes"

	"github.com/stretchr/testify/require"
)

func TestLoadUITheme(t *testing.T) {
	t.Setenv("DIGEST_TEST_THEME", "ink")
	const base = `
miniflux:
  host: https://reader.example.test
  api_token: test-token
digests:
  - title: Daily news
    schedule: "@daily"
`
	for _, test := range []struct {
		name, ui, want string
	}{
		{"omitted", "", themes.DefaultID},
		{"empty string", "ui:\n  theme: \"\"\n", themes.DefaultID},
		{"bare key", "ui:\n  theme:\n", themes.DefaultID},
		{"explicit default", "ui:\n  theme: default\n", themes.DefaultID},
		{"named theme", "ui:\n  theme: paper\n", "paper"},
		{"interpolated", "ui:\n  theme: \"${DIGEST_TEST_THEME}\"\n", "ink"},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg, err := loadInterpolationConfig(t, base+test.ui)
			require.NoError(t, err)
			require.Equal(t, test.want, cfg.UI.Theme)
		})
	}

	_, err := loadInterpolationConfig(t, base+"ui:\n  theme: not-a-theme\n")
	require.ErrorContains(t, err, "UI.Theme")

	_, err = loadInterpolationConfig(t, base+"ui:\n  theme: paper-ember\n")
	require.ErrorContains(t, err, "UI.Theme")

	_, err = loadInterpolationConfig(t, base+"    theme: paper\n")
	require.ErrorContains(t, err, "digests[0].theme")
}

func TestUIThemeSchemaMatchesCatalog(t *testing.T) {
	contents, err := os.ReadFile("../../config.schema.json")
	require.NoError(t, err)
	var schema struct {
		Properties struct {
			UI struct {
				Properties struct {
					Theme struct {
						Default string
						AnyOf   []json.RawMessage
					}
				}
			}
		}
		Definitions struct {
			Digest struct {
				AdditionalProperties json.RawMessage
				Properties           map[string]json.RawMessage
			}
		}
	}
	require.NoError(t, json.Unmarshal(contents, &schema))
	theme := schema.Properties.UI.Properties.Theme
	require.Equal(t, themes.DefaultID, theme.Default)
	require.Len(t, theme.AnyOf, 3)

	catalog, err := themes.Catalog()
	require.NoError(t, err)
	wantIDs := []string{themes.DefaultID}
	for _, preset := range catalog {
		wantIDs = append(wantIDs, preset.ID)
	}
	var namedThemes struct{ Enum []string }
	require.NoError(t, json.Unmarshal(theme.AnyOf[0], &namedThemes))
	require.ElementsMatch(t, wantIDs, namedThemes.Enum)
	require.JSONEq(t, `{"enum":["",null]}`, string(theme.AnyOf[1]))
	require.JSONEq(t, `{"$ref":"#/definitions/environmentVariable"}`, string(theme.AnyOf[2]))
	require.JSONEq(t, "false", string(schema.Definitions.Digest.AdditionalProperties))
	require.NotContains(t, schema.Definitions.Digest.Properties, "theme")

	ids, err := themes.IDs()
	require.NoError(t, err)
	require.ElementsMatch(t, wantIDs, ids)
}
