package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const validDigestConfig = `
miniflux:
  host: https://miniflux.example.test
  api_token: test-token
digests:
  - title: Daily News
    schedule: "@daily"
`

func TestLoadValidatesDigestPolicy(t *testing.T) {
	const recipient = `    email:
      to: reader@example.test
`
	const validSMTP = `smtp:
  host: smtp.example.test
`
	const digestHost = `    host: https://digest.example.test
`
	for _, test := range []struct {
		name string
		yaml string
		err  string
	}{
		{"requires Miniflux host", strings.Replace(validDigestConfig, "  host: https://miniflux.example.test\n", "", 1), "Miniflux.Host"},
		{"requires Miniflux token", strings.Replace(validDigestConfig, "  api_token: test-token\n", "", 1), "Miniflux.ApiToken"},
		{"requires a digest", strings.Split(validDigestConfig, "digests:")[0], "Digests"},
		{"rejects invalid schedule", strings.Replace(validDigestConfig, `"@daily"`, `"not a schedule"`, 1), "Digests[0].Schedule"},
		{"rejects invalid view", validDigestConfig + "    view: unknown\n", "Digests[0].View"},
		{"AI requires credentials", validDigestConfig + "    view: ai\n", "AI.ApiKey"},
		{"delivery requires SMTP host", validDigestConfig + recipient + digestHost, "Smtp.Host"},
		{"delivery requires digest host", validDigestConfig + recipient + validSMTP, "Digests.Host"},
		{"rejects malformed recipient", validDigestConfig + digestHost + "    email:\n      to: invalid-email\n" + validSMTP, "Email.To"},
		{"rejects malformed sender", validDigestConfig + digestHost + recipient + "      from: invalid-email\n" + validSMTP, "Email.From"},
		{"rejects out-of-range SMTP port", validDigestConfig + "smtp:\n  port: 65536\n", "Smtp.Port"},
		{"rejects conflicting slugs", validDigestConfig + "  - title: DAILY NEWS\n    schedule: '@weekly'\n", "unique_slug"},
		{"rejects empty slug", strings.Replace(validDigestConfig, "Daily News", "'!!!'", 1), "invalid_slug"},
		{"rejects invalid filter logic", validDigestConfig + "    filters:\n      logic: xor\n", "Filters.Logic"},
		{"rejects invalid filter regex", validDigestConfig + "    filters:\n      feed_title_patterns: ['[']\n", "Filters.FeedTitlePatterns"},
		{"rejects unknown nested key", validDigestConfig + "    filters:\n      made_up: true\n", "digests[0].filters.made_up"},
		{"requires category title", validDigestConfig + "    categories:\n      - description: No title\n", "Categories[0].Title"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := loadInterpolationConfig(t, test.yaml)
			require.ErrorContains(t, err, test.err)
		})
	}
}

func TestLoadAppliesDefaultsWithoutOverwritingExplicitSettings(t *testing.T) {
	cfg, err := loadInterpolationConfig(t, validDigestConfig+`  - title: Custom News
    schedule: "@every 2h"
    view: category
    compress: false
    send_if_empty: false
    filters:
      logic: and
    email:
      attach_files: false
  - title: Scheduled News
    schedule: "0 8 * * *"
`)
	require.NoError(t, err)
	require.Len(t, cfg.Digests, 3)
	require.Equal(t, 587, cfg.Smtp.Port)

	defaults := cfg.Digests[0]
	require.Equal(t, "date", defaults.View)
	require.Equal(t, "OR", defaults.Filters.Logic)
	require.True(t, *defaults.Compress)
	require.True(t, *defaults.SendIfEmpty)
	require.True(t, *defaults.Email.AttachFiles)

	custom := cfg.Digests[1]
	require.Equal(t, "category", custom.View)
	require.Equal(t, "AND", custom.Filters.Logic)
	require.False(t, *custom.Compress)
	require.False(t, *custom.SendIfEmpty)
	require.False(t, *custom.Email.AttachFiles)
}
