package processor

import (
	"errors"
	"os"
	"testing"
	"time"

	"miniflux-digest/internal/app"
	"miniflux-digest/internal/config"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockDigestService struct {
	buildDigestDataFunc func(entries []*models.Entry, icons map[int64]*models.FeedIcon, view string, digestHost string, categories []config.ConfigCategory, digestTitle string) *models.OverviewTemplateData
}

func (m *mockDigestService) BuildDigestData(entries []*models.Entry, icons map[int64]*models.FeedIcon, view string, digestHost string, categories []config.ConfigCategory, digestTitle string) *models.OverviewTemplateData {
	return m.buildDigestDataFunc(entries, icons, view, digestHost, categories, digestTitle)
}

type mockArchiveService struct {
	makeArchiveHTMLFunc func(data *models.OverviewTemplateData, compress bool) (*os.File, []*os.File, error)
}

func (m *mockArchiveService) MakeArchiveHTML(data *models.OverviewTemplateData, compress bool) (*os.File, []*os.File, error) {
	return m.makeArchiveHTMLFunc(data, compress)
}

func (m *mockArchiveService) CleanArchive(time.Duration) {}

func TestProcessDigestMarkEntriesRead(t *testing.T) {
	archiveErr := errors.New("archive unavailable")
	tests := []struct {
		name        string
		markAsRead  bool
		empty       bool
		archiveErr  error
		markReadErr error
		wantEvents  []string
	}{
		{name: "only owned entries after successful archive", markAsRead: true, wantEvents: []string{"archive", "mark read"}},
		{name: "archive error", markAsRead: true, archiveErr: archiveErr, wantEvents: []string{"archive"}},
		{name: "marking disabled", wantEvents: []string{"archive"}},
		{name: "empty digest", markAsRead: true, empty: true},
		{name: "mark read error does not fail digest", markAsRead: true, markReadErr: errors.New("write unavailable"), wantEvents: []string{"archive", "mark read"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entries := []*models.Entry{{ID: 3, FeedID: 103, FeedTitle: "Earlier digest"}}
			if !test.empty {
				entries = append(entries, &models.Entry{ID: 1, FeedID: 101}, &models.Entry{ID: 2, FeedID: 102})
			}

			var events []string
			var archivedOverview *os.File
			var archivedGroups []*os.File
			overviewData := &models.OverviewTemplateData{}
			client := &testutil.MockMinifluxClient{
				GetAllUnreadEntriesFunc: func() ([]*models.Entry, error) { return entries, nil },
				FeedIconFunc: func(feedID int64) (*models.FeedIcon, error) {
					return &models.FeedIcon{FeedID: feedID}, nil
				},
				MarkEntriesReadFunc: func(entryIDs []int64) error {
					events = append(events, "mark read")
					assert.Equal(t, []int64{1, 2}, entryIDs)
					return test.markReadErr
				},
			}
			archive := &mockArchiveService{
				makeArchiveHTMLFunc: func(data *models.OverviewTemplateData, _ bool) (*os.File, []*os.File, error) {
					events = append(events, "archive")
					require.Len(t, data.Entries, 2)
					assert.Equal(t, []int64{1, 2}, []int64{data.Entries[0].ID, data.Entries[1].ID})
					if test.archiveErr != nil {
						return nil, nil, test.archiveErr
					}
					archiveDir := t.TempDir()
					overview, err := os.CreateTemp(archiveDir, "overview-*.html")
					require.NoError(t, err)
					t.Cleanup(func() { _ = overview.Close() })
					group, err := os.CreateTemp(archiveDir, "group-*.html")
					require.NoError(t, err)
					t.Cleanup(func() { _ = group.Close() })
					archivedOverview, archivedGroups = overview, []*os.File{group}
					return archivedOverview, archivedGroups, nil
				},
			}
			digest := &mockDigestService{
				buildDigestDataFunc: func(entries []*models.Entry, _ map[int64]*models.FeedIcon, _, _ string, _ []config.ConfigCategory, _ string) *models.OverviewTemplateData {
					overviewData.Entries = entries
					return overviewData
				},
			}
			compress := true
			application := app.NewApp(
				app.WithConfig(&config.Config{Digests: []config.ConfigDigest{
					{Filters: config.ConfigFilters{FeedTitles: []string{"Earlier digest"}}},
					{MarkAsRead: test.markAsRead, Compress: &compress, View: "category"},
				}}),
				app.WithMinifluxClientService(client),
				app.WithArchiveService(archive),
				app.WithDigestService(digest),
			)

			overview, groups, data, err := ProcessDigest(application, 1)

			assert.Equal(t, test.wantEvents, events)
			if test.archiveErr != nil {
				require.ErrorIs(t, err, test.archiveErr)
				return
			}
			require.NoError(t, err)
			assert.Same(t, overviewData, data)
			if test.empty {
				assert.Empty(t, overviewData.Entries)
				assert.Nil(t, overview)
				assert.Nil(t, groups)
			} else {
				assert.Same(t, archivedOverview, overview)
				assert.Equal(t, archivedGroups, groups)
			}
		})
	}
}
