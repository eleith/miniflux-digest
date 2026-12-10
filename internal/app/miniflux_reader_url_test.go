package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	miniflux "miniflux.app/v2/client"
)

func TestMinifluxReaderBase(t *testing.T) {
	tests := []struct {
		name string
		host string
		want string
	}{
		{name: "root", host: "https://reader.test", want: "https://reader.test"},
		{name: "root with slash", host: "http://reader.test:8080/", want: "http://reader.test:8080"},
		{name: "prefix", host: "https://reader.test/rss", want: "https://reader.test/rss"},
		{name: "prefix with slash", host: "https://reader.test/rss/", want: "https://reader.test/rss"},
		{name: "API suffix", host: "https://reader.test/v1", want: "https://reader.test"},
		{name: "one API suffix", host: "https://reader.test/rss/v1/v1/", want: "https://reader.test/rss/v1"},
		{name: "encoded path", host: "https://reader.test/team%2Fdocs//a%20b/v1/", want: "https://reader.test/team%2Fdocs//a%20b"},
		{name: "strip credentials query and fragment", host: "https://user:pass@reader.test/rss/v1/?key=test#secret", want: "https://reader.test/rss"},
		{name: "strip empty query", host: "https://reader.test/rss?", want: "https://reader.test/rss"},
		{name: "do not trim hostname", host: "https://v1/", want: "https://v1"},
		{name: "malformed escape", host: "https://reader.test/%zz"},
		{name: "without hostname", host: "https://:8080/rss"},
		{name: "port out of range", host: "https://reader.test:65536/rss"},
		{name: "wrong scheme", host: "ftp://reader.test/rss"},
		{name: "relative", host: "/rss"},
		{name: "missing"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, minifluxReaderBase(test.host))
		})
	}
}

func TestMinifluxEntryWithoutReaderLinkKeepsPermalink(t *testing.T) {
	const permalink = "https://publisher.test/article"
	tests := []struct {
		name   string
		host   string
		feedID int64
	}{
		{name: "invalid reader base", host: "/relative", feedID: 4},
		{name: "missing feed ID", host: "https://reader.test"},
		{name: "negative feed ID", host: "https://reader.test", feedID: -4},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wrapper := NewMinifluxClientWrapper(test.host, "test-token")
			entry := wrapper.digestEntryFromMiniflux(&miniflux.Entry{ID: 17, FeedID: test.feedID, URL: permalink})
			assert.Empty(t, entry.ReaderURL)
			assert.Equal(t, permalink, entry.URL)
		})
	}
}
