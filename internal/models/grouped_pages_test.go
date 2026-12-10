package models_test

import (
	"testing"
	"time"

	"miniflux-digest/internal/models"

	"github.com/stretchr/testify/require"
)

func TestGroupedPages(t *testing.T) {
	firstIcon := &models.FeedIcon{FeedID: 1, Data: "first icon"}
	secondIcon := &models.FeedIcon{FeedID: 2, Data: "second icon"}
	thirdIcon := &models.FeedIcon{FeedID: 3, Data: "third icon"}
	first := &models.PrimaryGroupDigestData{
		Slug:       "technology",
		TotalFeeds: 3,
		SubGroups: []*models.EntryGroup{
			{Entries: []*models.Entry{{FeedID: 2}, {FeedID: 1}}},
			{Entries: []*models.Entry{{FeedID: 2}, {FeedID: 4}}},
		},
	}
	second := &models.PrimaryGroupDigestData{
		Slug:       "science",
		TotalFeeds: 2,
		SubGroups:  []*models.EntryGroup{{Entries: []*models.Entry{{FeedID: 3}, {FeedID: 2}}}},
	}
	digest := &models.OverviewTemplateData{
		GeneratedDate: time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
		DigestHost:    "https://digest.example.test",
		FeedIcons:     []*models.FeedIcon{firstIcon, secondIcon, thirdIcon},
		PrimaryGroups: []*models.PrimaryGroupDigestData{first, second},
	}

	pages := digest.GroupedPages()

	require.Equal(t, []models.GroupedDigestPageData{
		{
			PrimaryGroup:  first,
			FeedIcons:     []*models.FeedIcon{secondIcon, firstIcon},
			GeneratedDate: digest.GeneratedDate,
			TotalEntries:  4,
			TotalFeeds:    3,
			DigestHost:    digest.DigestHost,
		},
		{
			PrimaryGroup:  second,
			FeedIcons:     []*models.FeedIcon{thirdIcon, secondIcon},
			GeneratedDate: digest.GeneratedDate,
			TotalEntries:  2,
			TotalFeeds:    2,
			DigestHost:    digest.DigestHost,
		},
	}, pages)
}
