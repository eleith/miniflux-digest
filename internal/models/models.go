package models

import (
	"time"
)

type PrimaryGroup struct {
	ID      int64
	Title   string
	Entries []*Entry
}

type Entry struct {
	ID          int64
	Title       string
	URL         string
	ReaderURL   string
	SiteURL     string
	Content     string
	FeedID      int64
	FeedTitle   string
	GroupID     int64
	GroupTitle  string
	CommentsURL string
	Date        time.Time
}

type Feed struct {
	ID          int64
	Title       string
	Description string
}

type Category struct {
	ID          int64
	Title       string
	Description string
}

type FeedIcon struct {
	FeedID int64
	Data   string
}

type OverviewTemplateData struct {
	DigestTitle      string
	DigestSlug       string
	Entries          []*Entry
	GeneratedDate    time.Time
	FeedIcons        []*FeedIcon
	EntryGroups      []*EntryGroup
	PrimaryGroups    []*PrimaryGroupDigestData
	TotalEntries     int
	TotalFeeds       int
	DigestHost       string
	VisitStatePrefix string
}

type EntryGroup struct {
	Title        string
	Entries      []*Entry
	Slug         string
	TotalEntries int
	TotalFeeds   int
	IsStory      bool
}

type GroupTemplateData struct {
	Title         string
	Entries       []*Entry
	GeneratedDate time.Time
	FeedIcons     []*FeedIcon
}

type GroupedEntriesTemplateData struct {
	EntryGroup    *EntryGroup
	GeneratedDate time.Time
	FeedIcons     []*FeedIcon
}

type StoryPreview struct {
	Titles       []string
	TotalStories int
}

type PrimaryGroupDigestData struct {
	ID           int64
	Title        string
	Slug         string
	SubGroups    []*EntryGroup
	StoryPreview *StoryPreview
	TotalEntries int
	TotalFeeds   int
}

type GroupedDigestPageData struct {
	PrimaryGroup     *PrimaryGroupDigestData
	FeedIcons        []*FeedIcon
	GeneratedDate    time.Time
	TotalEntries     int
	TotalFeeds       int
	DigestHost       string
	VisitStatePrefix string
}
