package app

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"miniflux-digest/internal/models"
	miniflux "miniflux.app/v2/client"
)

const minifluxUnreadPageSize = 1000

type MinifluxClientWrapper struct {
	client     *miniflux.Client
	readerBase string
}

func NewMinifluxClientWrapper(host, token string) *MinifluxClientWrapper {
	return &MinifluxClientWrapper{
		client:     miniflux.NewClient(host, token),
		readerBase: minifluxReaderBase(host),
	}
}

func minifluxReaderBase(host string) string {
	base, err := url.Parse(host)
	if err != nil {
		return ""
	}
	isAbsoluteHTTPURL := (base.Scheme == "http" || base.Scheme == "https") && base.Hostname() != ""
	if !isAbsoluteHTTPURL {
		return ""
	}
	if port := base.Port(); port != "" {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return ""
		}
	}
	origin := url.URL{Scheme: base.Scheme, Host: base.Host}

	// Match the SDK's suffix trimming without cleaning the escaped deployment path.
	path := strings.TrimSuffix(base.EscapedPath(), "/")
	path = strings.TrimSuffix(path, "/v1")
	return origin.String() + path
}

func (m *MinifluxClientWrapper) FeedIcon(feedID int64) (*models.FeedIcon, error) {
	icon, err := m.client.FeedIcon(feedID)

	if err != nil {
		return nil, err
	}

	return &models.FeedIcon{
		FeedID: feedID,
		Data:   icon.Data,
	}, nil
}

func (m *MinifluxClientWrapper) GetAllUnreadEntries() ([]*models.Entry, error) {
	filter := miniflux.Filter{
		Status:    miniflux.EntryStatusUnread,
		Order:     "id",
		Direction: "desc",
		Limit:     minifluxUnreadPageSize,
		Offset:    -1, // The SDK omits offset when it is negative.
	}

	var entries []*models.Entry
	for {
		page, err := m.client.Entries(&filter)
		if err != nil {
			return nil, fmt.Errorf("fetch unread entries before entry ID %d: %w", filter.BeforeEntryID, err)
		}
		if len(page.Entries) == 0 {
			break
		}

		lastSeenEntryID := filter.BeforeEntryID
		for _, entry := range page.Entries {
			if entry == nil {
				return nil, fmt.Errorf("miniflux: null unread entry before entry ID %d", lastSeenEntryID)
			}
			if entry.ID <= 0 {
				return nil, fmt.Errorf("miniflux: invalid unread entry ID %d", entry.ID)
			}
			continuesDescending := lastSeenEntryID == 0 || entry.ID < lastSeenEntryID
			if !continuesDescending {
				return nil, fmt.Errorf("miniflux: unread entry ID %d out of order after %d", entry.ID, lastSeenEntryID)
			}
			entries = append(entries, m.digestEntryFromMiniflux(entry))
			lastSeenEntryID = entry.ID
		}
		filter.BeforeEntryID = lastSeenEntryID
	}

	slices.SortFunc(entries, func(a, b *models.Entry) int {
		if byDate := a.Date.Compare(b.Date); byDate != 0 {
			return byDate
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return entries, nil
}

func (m *MinifluxClientWrapper) digestEntryFromMiniflux(entry *miniflux.Entry) *models.Entry {
	digestEntry := &models.Entry{
		ID:          entry.ID,
		Title:       entry.Title,
		URL:         entry.URL,
		Content:     entry.Content,
		FeedID:      entry.FeedID,
		CommentsURL: entry.CommentsURL,
		Date:        entry.Date,
	}
	if m.readerBase != "" && entry.FeedID > 0 {
		digestEntry.ReaderURL = fmt.Sprintf("%s/feed/%d/entry/%d", m.readerBase, entry.FeedID, entry.ID)
	}
	if entry.Feed != nil {
		digestEntry.FeedTitle = entry.Feed.Title
		digestEntry.SiteURL = entry.Feed.SiteURL
		if entry.Feed.Category != nil {
			digestEntry.GroupID = entry.Feed.Category.ID
			digestEntry.GroupTitle = entry.Feed.Category.Title
		}
	}
	return digestEntry
}

func (m *MinifluxClientWrapper) MarkEntriesRead(entryIDs []int64) error {
	return m.client.UpdateEntries(entryIDs, miniflux.EntryStatusRead)
}
