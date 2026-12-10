package services

import "miniflux-digest/internal/models"

type MinifluxClientService interface {
	FeedIcon(feedID int64) (*models.FeedIcon, error)
	GetAllUnreadEntries() ([]*models.Entry, error)
	MarkEntriesRead(entryIDs []int64) error
}
