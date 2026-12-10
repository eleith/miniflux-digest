package app_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"miniflux-digest/internal/app"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	miniflux "miniflux.app/v2/client"
)

type unreadPage struct {
	expectedBeforeID string
	entries          miniflux.Entries
	reportedTotal    int
	errorStatus      int
}

func newUnreadEntriesClient(t *testing.T, pages []unreadPage) *app.MinifluxClientWrapper {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		index := int(calls.Add(1)) - 1
		if index >= len(pages) {
			t.Errorf("unexpected extra unread page request: %s", r.URL)
			http.Error(w, "unexpected page", http.StatusBadRequest)
			return
		}
		page := pages[index]
		query := url.Values{
			"status":    {"unread"},
			"order":     {"id"},
			"direction": {"desc"},
			"limit":     {"1000"},
		}
		if page.expectedBeforeID != "" {
			query.Set("before_entry_id", page.expectedBeforeID)
		}
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/entries", r.URL.Path)
		assert.Equal(t, query, r.URL.Query())
		if page.errorStatus != 0 {
			http.Error(w, "page unavailable", page.errorStatus)
			return
		}
		entries := page.entries
		if entries == nil {
			entries = miniflux.Entries{}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(miniflux.EntryResultSet{Total: page.reportedTotal, Entries: entries}); err != nil {
			t.Errorf("write unread page: %v", err)
		}
	}))
	t.Cleanup(func() {
		server.Close()
		assert.Equal(t, len(pages), int(calls.Load()), "unread page requests")
	})
	return app.NewMinifluxClientWrapper(miniflux.NewClient(server.URL, "test-token"))
}

func TestGetAllUnreadEntriesReturnsEveryPageInChronologicalOrder(t *testing.T) {
	const total = 1001
	published := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	unread := make(miniflux.Entries, total)
	for i := range unread {
		id := int64(total - i)
		unread[i] = &miniflux.Entry{ID: id, FeedID: 1 + id%2, Date: published}
	}
	unread[0].Date = published.Add(-time.Hour)
	unread[1000].Feed = &miniflux.Feed{
		Title:    "Second feed",
		SiteURL:  "https://example.test/second",
		Category: &miniflux.Category{ID: 8, Title: "Research"},
	}
	client := newUnreadEntriesClient(t, []unreadPage{
		{entries: unread[:1000], reportedTotal: 1001},
		{expectedBeforeID: "2", entries: unread[1000:], reportedTotal: 1},
		{expectedBeforeID: "1", reportedTotal: 1},
	})

	entries, err := client.GetAllUnreadEntries()
	require.NoError(t, err)
	require.Len(t, entries, total)
	assert.Equal(t, int64(total), entries[0].ID)
	for i, entry := range entries[1:] {
		id := int64(i + 1)
		require.Equal(t, id, entry.ID, "position %d", i+1)
		require.Equal(t, 1+id%2, entry.FeedID)
	}
	assert.Equal(t, "Second feed", entries[1].FeedTitle)
	assert.Equal(t, "https://example.test/second", entries[1].SiteURL)
	assert.Equal(t, int64(8), entries[1].GroupID)
	assert.Equal(t, "Research", entries[1].GroupTitle)
}

func TestGetAllUnreadEntriesContinuesAfterShortPage(t *testing.T) {
	client := newUnreadEntriesClient(t, []unreadPage{
		{entries: miniflux.Entries{{ID: 3}, {ID: 2}}, reportedTotal: 3},
		{expectedBeforeID: "2", entries: miniflux.Entries{{ID: 1}}, reportedTotal: 1},
		{expectedBeforeID: "1"},
	})
	entries, err := client.GetAllUnreadEntries()
	require.NoError(t, err)
	require.Len(t, entries, 3)
	assert.Equal(t, int64(1), entries[0].ID)
}

func TestGetAllUnreadEntriesStopsOnEmptyFirstPage(t *testing.T) {
	client := newUnreadEntriesClient(t, []unreadPage{{}})
	entries, err := client.GetAllUnreadEntries()
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestGetAllUnreadEntriesDoesNotReturnPartialResultsOnError(t *testing.T) {
	client := newUnreadEntriesClient(t, []unreadPage{
		{entries: miniflux.Entries{{ID: 2}}},
		{expectedBeforeID: "2", errorStatus: http.StatusBadGateway},
	})
	entries, err := client.GetAllUnreadEntries()
	require.ErrorContains(t, err, "before entry ID 2")
	assert.Nil(t, entries)
}

func TestGetAllUnreadEntriesRejectsInvalidPage(t *testing.T) {
	tests := []struct {
		name  string
		pages []unreadPage
	}{
		{
			name: "overlap with previous page",
			pages: []unreadPage{
				{entries: miniflux.Entries{{ID: 2}}},
				{expectedBeforeID: "2", entries: miniflux.Entries{{ID: 2}, {ID: 1}}},
			},
		},
		{name: "out of order", pages: []unreadPage{{entries: miniflux.Entries{{ID: 1}, {ID: 2}}}}},
		{name: "nonpositive ID", pages: []unreadPage{{entries: miniflux.Entries{{ID: 0}}}}},
		{name: "null entry", pages: []unreadPage{{entries: miniflux.Entries{nil}}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := newUnreadEntriesClient(t, test.pages)
			entries, err := client.GetAllUnreadEntries()
			require.Error(t, err)
			assert.Nil(t, entries)
		})
	}
}
