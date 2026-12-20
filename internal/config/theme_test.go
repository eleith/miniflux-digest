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
		{"blank", "ui:\n  theme:\n", themes.DefaultID},
		{"interpolated", "ui:\n  theme: \"${DIGEST_TEST_THEME}\"\n", "ink"},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg, err := loadInterpolationConfig(t, base+test.ui)
			require.NoError(t, err)
			require.Equal(t, test.want, cfg.UI.Theme)
		})
	}

	for name, id := range map[string]string{"retired ID": "paper-ember", "wrong case": "Paper"} {
		t.Run(name, func(t *testing.T) {
			_, err := loadInterpolationConfig(t, base+"ui:\n  theme: "+id+"\n")
			require.ErrorContains(t, err, "UI.Theme")
		})
	}

	_, err := loadInterpolationConfig(t, base+"    theme: paper\n")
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
	var idsInSchema []string
	var allowsBlank, allowsEnvironment bool
	for _, raw := range theme.AnyOf {
		var alternative struct {
			Enum []*string
			Ref  string `json:"$ref"`
		}
		require.NoError(t, json.Unmarshal(raw, &alternative))
		allowsEnvironment = allowsEnvironment || alternative.Ref == "#/definitions/environmentVariable"
		for _, id := range alternative.Enum {
			if id == nil || *id == "" {
				allowsBlank = true
			} else {
				idsInSchema = append(idsInSchema, *id)
			}
		}
	}
	ids, err := themes.IDs()
	require.NoError(t, err)
	require.ElementsMatch(t, ids, idsInSchema)
	require.True(t, allowsBlank && allowsEnvironment, "schema must allow blank and interpolated themes")
	require.JSONEq(t, "false", string(schema.Definitions.Digest.AdditionalProperties))
	require.NotContains(t, schema.Definitions.Digest.Properties, "theme")
}
