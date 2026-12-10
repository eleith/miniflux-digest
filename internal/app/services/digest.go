package services

import (
	"miniflux-digest/internal/config"
	"miniflux-digest/internal/models"
)

type DigestService interface {
	BuildDigestData(entries []*models.Entry, icons map[int64]*models.FeedIcon, digest config.ConfigDigest) *models.OverviewTemplateData
}
