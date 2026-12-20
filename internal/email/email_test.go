package email

import (
	"os"
	"testing"
	"time"

	"miniflux-digest/internal/config"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/templates"

	"github.com/stretchr/testify/require"
)

func TestPrepareDigestLinksToArchiveAndHonorsAttachmentSetting(t *testing.T) {
	service := EmailServiceImpl{EmailTemplate: templates.EmailTemplate}
	digest := config.ConfigDigest{Host: "https://digest.example.test"}
	data := &models.OverviewTemplateData{
		DigestSlug:    "daily",
		GeneratedDate: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		Entries:       []*models.Entry{{ID: 1}},
		TotalEntries:  1,
	}
	groupPage, err := os.CreateTemp(t.TempDir(), "group-*.html")
	require.NoError(t, err)
	t.Cleanup(func() { _ = groupPage.Close() })
	groupPages := []*os.File{groupPage}

	const archiveURL = "https://digest.example.test/archive/daily/2026-01-02/index.html"
	const attachmentHint = "HTML files are attached"
	body, attachments, err := service.prepareDigest(digest, groupPages, data)
	require.NoError(t, err)
	require.Contains(t, body, archiveURL)
	require.Contains(t, body, attachmentHint)
	require.Equal(t, groupPages, attachments)

	attachFiles := false
	digest.Email.AttachFiles = &attachFiles
	body, attachments, err = service.prepareDigest(digest, groupPages, data)
	require.NoError(t, err)
	require.Contains(t, body, archiveURL)
	require.NotContains(t, body, attachmentHint)
	require.Empty(t, attachments)
}
