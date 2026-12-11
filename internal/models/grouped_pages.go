package models

func (d *OverviewTemplateData) GroupedPages() []GroupedDigestPageData {
	iconsByFeed := make(map[int64]*FeedIcon, len(d.FeedIcons))
	for _, icon := range d.FeedIcons {
		iconsByFeed[icon.FeedID] = icon
	}

	pages := make([]GroupedDigestPageData, 0, len(d.PrimaryGroups))
	for _, group := range d.PrimaryGroups {
		page := GroupedDigestPageData{
			PrimaryGroup:     group,
			GeneratedDate:    d.GeneratedDate,
			TotalFeeds:       group.TotalFeeds,
			DigestHost:       d.DigestHost,
			VisitStatePrefix: d.VisitStatePrefix,
		}
		includedFeedIcons := make(map[int64]bool)
		for _, subgroup := range group.SubGroups {
			page.TotalEntries += len(subgroup.Entries)
			for _, entry := range subgroup.Entries {
				feedID := entry.FeedID
				if includedFeedIcons[feedID] {
					continue
				}
				if icon := iconsByFeed[feedID]; icon != nil {
					page.FeedIcons = append(page.FeedIcons, icon)
					includedFeedIcons[feedID] = true
				}
			}
		}
		pages = append(pages, page)
	}
	return pages
}
