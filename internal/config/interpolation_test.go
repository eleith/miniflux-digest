package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadInterpolatesEnvironment(t *testing.T) {
	const token = "token: # literal\n${DUMMY_NOT_EXPANDED} $$"
	t.Setenv("DIGEST_TEST_TOKEN", token)
	t.Setenv("DIGEST_TEST_HOST", "https://miniflux.example.com")
	t.Setenv("DIGEST_TEST_TITLE", "Daily News")
	t.Setenv("DIGEST_TEST_EMPTY", "")
	t.Setenv("DIGEST_TEST_UNSET", "")
	require.NoError(t, os.Unsetenv("DIGEST_TEST_UNSET"))

	cfg, err := loadInterpolationConfig(t, `
MINIFLUX:
  host: "${DIGEST_TEST_UNSET:-${DIGEST_TEST_HOST}}"
  api_token: "${DIGEST_TEST_TOKEN:?set the token}"
smtp:
  !tag password: "${DIGEST_TEST_TOKEN}"
DIGESTS:
  - title: "${DIGEST_TEST_UNSET:?the lowercase section takes precedence}"
unused: &unused
  schedule: "${DIGEST_TEST_UNSET:?this anchor is never used}"
digest_defaults: &digest_defaults
  schedule: "${DIGEST_TEST_EMPTY:-@daily}"
digests:
  - <<: *digest_defaults
    title: "$DIGEST_TEST_TITLE"
    filters:
      feed_titles: ["$${LITERAL}", "${DIGEST_TEST_UNSET}", "${DIGEST_TEST_EMPTY-fallback}", "${DIGEST_TEST_TITLE:+Selected}"]
      site_url_patterns: ['example\.com$']
  - <<: *digest_defaults
    title: "Weekly News"
    schedule: "@weekly"
`)
	require.NoError(t, err)
	require.Equal(t, "https://miniflux.example.com", cfg.Miniflux.Host)
	require.Equal(t, token, cfg.Miniflux.ApiToken)
	require.Equal(t, token, cfg.Smtp.Password)
	require.Len(t, cfg.Digests, 2)
	require.Equal(t, "Daily News", cfg.Digests[0].Title)
	require.Equal(t, "@daily", cfg.Digests[0].Schedule)
	require.Equal(t, []string{"${LITERAL}", "", "", "Selected"}, cfg.Digests[0].Filters.FeedTitles)
	require.Equal(t, []string{`example\.com$`}, cfg.Digests[0].Filters.SiteURLPatterns)
	require.Equal(t, "Weekly News", cfg.Digests[1].Title)
	require.Equal(t, "@weekly", cfg.Digests[1].Schedule)
}

func TestLoadAIOptions(t *testing.T) {
	t.Setenv("DIGEST_TEST_MODEL", "gemini-4-hydrogen")
	t.Setenv("DIGEST_TEST_THINKING_LEVEL", "low")
	const base = `
miniflux:
  host: https://miniflux.example.com
  api_token: test-token
digests:
  - title: Daily News
    schedule: "@daily"
`
	cfg, err := loadInterpolationConfig(t, base+`ai:
  model: "${DIGEST_TEST_MODEL}"
  thinking_level: "${DIGEST_TEST_THINKING_LEVEL}"
`)
	require.NoError(t, err)
	require.Equal(t, ConfigAI{Model: "gemini-4-hydrogen", ThinkingLevel: "low"}, cfg.AI)

	_, err = loadInterpolationConfig(t, base+`ai:
  thinking_level: lwo
`)
	require.ErrorContains(t, err, "ThinkingLevel")

	_, err = loadInterpolationConfig(t, base+`ai:
  thinking_level: xhigh
`)
	require.ErrorContains(t, err, "ai.thinking_level xhigh is not supported by gemini-3.5-flash-lite")

	_, err = loadInterpolationConfig(t, base+`ai:
  model: gemini-4-hydrogen
  thinking_level: minimal
`)
	require.ErrorContains(t, err, "ai.thinking_level minimal is not supported by gemini-4-hydrogen")

	_, err = loadInterpolationConfig(t, base+`ai:
  model: gemini-4-hydrogen
  thinking_level: xhigh
`)
	require.NoError(t, err)
}

func TestLoadCastsInterpolatedValues(t *testing.T) {
	t.Setenv("DIGEST_TEST_PORT", "465")
	t.Setenv("DIGEST_TEST_TRUE", "true")
	t.Setenv("DIGEST_TEST_FALSE", "False")

	cfg, err := loadInterpolationConfig(t, `
miniflux:
  host: "https://miniflux.example.com"
  api_token: "dummy-token"
SMTP:
  Port: "${DIGEST_TEST_PORT}"
  ssl: "${DIGEST_TEST_TRUE}"
digests:
  - title: "Daily News"
    schedule: "@daily"
    compress: "${DIGEST_TEST_FALSE}"
    mark_as_read: "${DIGEST_TEST_TRUE}"
    run_on_startup: "${DIGEST_TEST_TRUE}"
    send_if_empty: "${DIGEST_TEST_FALSE}"
    email:
      attach_files: "${DIGEST_TEST_FALSE}"
  - title: "Weekly News"
    schedule: "@weekly"
`)
	require.NoError(t, err)
	require.Equal(t, 465, cfg.Smtp.Port)
	require.True(t, cfg.Smtp.SSL)
	require.Len(t, cfg.Digests, 2)
	enabled, disabled := true, false
	require.Equal(t, &disabled, cfg.Digests[0].Compress)
	require.True(t, cfg.Digests[0].MarkAsRead)
	require.True(t, cfg.Digests[0].RunOnStartup)
	require.Equal(t, &disabled, cfg.Digests[0].SendIfEmpty)
	require.Equal(t, &disabled, cfg.Digests[0].Email.AttachFiles)
	require.Equal(t, &enabled, cfg.Digests[1].Compress)
}

func TestLoadInterpolationErrorsOmitSecretValues(t *testing.T) {
	const secret = "fake-secret-for-error-test"
	t.Setenv("DIGEST_TEST_SECRET", secret)
	t.Setenv("DIGEST_TEST_EMPTY", "")

	for _, tc := range []struct {
		name, setting, path, message string
	}{
		{"required", `password: "${DIGEST_TEST_EMPTY:?${DIGEST_TEST_SECRET}}"`, "smtp.password", "DIGEST_TEST_EMPTY"},
		{"malformed", `password: "fake-secret-for-error-test${}"`, "smtp.password", "invalid environment interpolation"},
		{"port", `port: "${DIGEST_TEST_SECRET}"`, "smtp.port", "expected a decimal integer"},
		{"boolean", `ssl: "${DIGEST_TEST_SECRET}"`, "smtp.ssl", "expected true or false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := loadInterpolationConfig(t, "smtp:\n  "+tc.setting+"\n")
			require.ErrorContains(t, err, tc.path)
			require.ErrorContains(t, err, tc.message)
			require.NotContains(t, err.Error(), secret)
		})
	}
}

func TestLoadUsesProcessEnvironmentOnly(t *testing.T) {
	t.Setenv("DIGEST_TEST_FILE_ONLY", "")
	require.NoError(t, os.Unsetenv("DIGEST_TEST_FILE_ONLY"))
	t.Setenv("MINIFLUX_API_TOKEN", "process-token")

	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("DIGEST_TEST_FILE_ONLY=file-value\n"), 0600))
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(`
miniflux:
  host: "https://miniflux.example.com"
  api_token: "literal-token"
smtp:
  password: "${DIGEST_TEST_FILE_ONLY:-fallback}"
digests:
  - title: "Daily News"
    schedule: "@daily"
`), 0600))

	cfg, err := Load(path)
	require.NoError(t, err)
	require.Equal(t, "literal-token", cfg.Miniflux.ApiToken)
	require.Equal(t, "fallback", cfg.Smtp.Password)
}

func loadInterpolationConfig(t *testing.T, contents string) (*Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(contents), 0600))
	return Load(path)
}
