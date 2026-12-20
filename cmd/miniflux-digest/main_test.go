package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"miniflux-digest/internal/app"
	"miniflux-digest/internal/config"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/themes"
	"miniflux-digest/internal/webserver"

	"github.com/stretchr/testify/require"
)

func TestHealthCheckHandler(t *testing.T) {
	response := httptest.NewRecorder()
	webserver.SetupServer(t.TempDir(), "").ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthcheck", nil))
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "OK", response.Body.String())
}

func TestArchiveRoutesServePagesWithoutListingDirectories(t *testing.T) {
	root := t.TempDir()
	for path, content := range map[string]string{"topics/story.html": "A story", "daily/index.html": "Daily digest"} {
		name := filepath.Join(root, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0755))
		require.NoError(t, os.WriteFile(name, []byte(content), 0600))
	}
	mux := webserver.SetupServer(root, "")
	for _, test := range []struct {
		path   string
		status int
		body   string
	}{
		{"/archive/topics/story.html", http.StatusOK, "A story"},
		{"/archive/daily/", http.StatusOK, "Daily digest"},
		{"/archive/topics/", http.StatusNotFound, ""},
	} {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			require.Equal(t, test.status, response.Code)
			if test.body != "" {
				require.Equal(t, test.body, response.Body.String())
			}
		})
	}
}

func TestInitServicesUsesThemeForNewArchives(t *testing.T) {
	cfg := &config.Config{
		Miniflux: config.ConfigMiniflux{Host: "https://reader.example.test", ApiToken: "test"},
		UI:       config.ConfigUI{Theme: "harbor"},
	}
	catalog, err := themes.Catalog()
	require.NoError(t, err)
	index := slices.IndexFunc(catalog, func(preset themes.Theme) bool { return preset.ID == cfg.UI.Theme })
	require.NotEqual(t, -1, index, "missing test theme %q", cfg.UI.Theme)
	marker := "--background-color: " + catalog[index].Light.PageBackground + ";"

	archiveDir := t.TempDir()
	application, err := initServices(cfg, archiveDir)
	require.NoError(t, err)

	olderOverview := filepath.Join(archiveDir, "daily", "2026-12-09", "index.html")
	require.NoError(t, os.MkdirAll(filepath.Dir(olderOverview), 0755))
	const savedHTML = "<!doctype html><title>Previously saved digest</title>"
	require.NoError(t, os.WriteFile(olderOverview, []byte(savedHTML), 0600))

	data := &models.OverviewTemplateData{
		DigestSlug:    "daily",
		GeneratedDate: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC),
		PrimaryGroups: []*models.PrimaryGroupDigestData{{Title: "News", Slug: "news"}},
	}
	overview, groups, err := application.ArchiveService.MakeArchiveHTML(data, true)
	require.NoError(t, err)
	for _, file := range append([]*os.File{overview}, groups...) {
		t.Cleanup(func() { require.NoError(t, file.Close()) })
	}
	require.Len(t, groups, 1)
	for _, file := range []*os.File{overview, groups[0]} {
		body, err := os.ReadFile(file.Name())
		require.NoError(t, err)
		require.Contains(t, string(body), marker)
	}
	olderHTML, err := os.ReadFile(olderOverview)
	require.NoError(t, err)
	require.Equal(t, savedHTML, string(olderHTML))
}

type emptyMinifluxClient struct{}

func (*emptyMinifluxClient) FeedIcon(int64) (*models.FeedIcon, error)      { return nil, nil }
func (*emptyMinifluxClient) GetAllUnreadEntries() ([]*models.Entry, error) { return nil, nil }
func (*emptyMinifluxClient) MarkEntriesRead([]int64) error                 { return nil }

type recordingEmailService struct{ sent bool }

func (m *recordingEmailService) Send(config.ConfigSmtp, config.ConfigDigest, *os.File, []*os.File, *models.OverviewTemplateData) error {
	m.sent = true
	return nil
}

type emptyDigestService struct{}

func (*emptyDigestService) BuildDigestData(entries []*models.Entry, _ map[int64]*models.FeedIcon, _, _ string, _ []config.ConfigCategory, _ string) *models.OverviewTemplateData {
	return &models.OverviewTemplateData{Entries: entries}
}

func TestDigestJobEmailPolicyForEmptyDigest(t *testing.T) {
	for _, test := range []struct {
		name        string
		smtpHost    string
		sendIfEmpty bool
		wantEmail   bool
	}{
		{"suppressed by digest setting", "smtp.example.test", false, false},
		{"allowed by digest setting", "smtp.example.test", true, true},
		{"no SMTP configured", "", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			mailer := &recordingEmailService{}
			cfg := &config.Config{
				Smtp:    config.ConfigSmtp{Host: test.smtpHost},
				Digests: []config.ConfigDigest{{Title: "Daily", SendIfEmpty: &test.sendIfEmpty}},
			}
			application := app.NewApp(
				app.WithConfig(cfg), app.WithEmailService(mailer), app.WithMinifluxClientService(&emptyMinifluxClient{}),
				app.WithDigestService(&emptyDigestService{}),
			)
			digestJob(application, 0, "test")
			require.Equal(t, test.wantEmail, mailer.sent)
		})
	}
}
