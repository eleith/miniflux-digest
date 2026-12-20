package archive

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"miniflux-digest/internal/models"

	"github.com/stretchr/testify/require"
)

func TestCleanArchiveRemovesExpiredFilesButKeepsRecentFiles(t *testing.T) {
	root := t.TempDir()
	archive := NewArchiveService(root, nil, nil)
	oldFile := filepath.Join(root, "old", "test.html")
	newFile := filepath.Join(root, "new", "test.html")
	for _, name := range []string{oldFile, newFile} {
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0755))
		require.NoError(t, os.WriteFile(name, []byte("digest"), 0600))
	}
	old := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(oldFile, old, old))

	archive.CleanArchive(24 * time.Hour)

	require.NoFileExists(t, oldFile)
	require.NoDirExists(t, filepath.Dir(oldFile))
	require.FileExists(t, newFile)
}

type archiveTemplateFunc func(io.Writer, any) error

func (f archiveTemplateFunc) Execute(w io.Writer, data any) error { return f(w, data) }

func TestMakeArchiveHTMLWritesOverviewAndEachTopic(t *testing.T) {
	overviewTemplate := archiveTemplateFunc(func(w io.Writer, _ any) error {
		_, err := io.WriteString(w, "overview")
		return err
	})
	topicTemplate := archiveTemplateFunc(func(w io.Writer, data any) error {
		page, ok := data.(*models.GroupedDigestPageData)
		require.True(t, ok, "topic template needs grouped page data")
		_, err := io.WriteString(w, page.PrimaryGroup.Title)
		return err
	})
	root := t.TempDir()
	archive := NewArchiveService(root, topicTemplate, overviewTemplate)
	data := &models.OverviewTemplateData{
		DigestSlug:    "daily",
		GeneratedDate: time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
		PrimaryGroups: []*models.PrimaryGroupDigestData{{Title: "Arts", Slug: "arts"}, {Title: "Science", Slug: "science"}},
	}

	overview, topics, err := archive.MakeArchiveHTML(data, false)
	require.NoError(t, err)
	for _, file := range append([]*os.File{overview}, topics...) {
		t.Cleanup(func() { _ = file.Close() })
	}
	require.Len(t, topics, 2)
	written := map[string]string{}
	for _, file := range append([]*os.File{overview}, topics...) {
		path, err := filepath.Rel(root, file.Name())
		require.NoError(t, err)
		body, err := os.ReadFile(file.Name())
		require.NoError(t, err)
		written[filepath.ToSlash(path)] = string(body)
	}
	require.Equal(t, map[string]string{
		"daily/2024-01-01/index.html":           "overview",
		"daily/2024-01-01/digests/arts.html":    "Arts",
		"daily/2024-01-01/digests/science.html": "Science",
	}, written)
}

func TestMakeArchiveHTMLReturnsWriteErrors(t *testing.T) {
	for _, test := range []struct {
		name, failedPage, wantError string
		wantPages                   []string
	}{
		{"overview write fails", "index.html", "write overview archive HTML", []string{"index.html"}},
		{"topic write fails", "second.html", `write archive HTML for group "second"`, []string{"index.html", "first.html", "second.html"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			pageTemplate := archiveTemplateFunc(func(w io.Writer, _ any) error {
				_, err := io.WriteString(w, "<p>Digest</p>")
				return err
			})
			archive := NewArchiveService(t.TempDir(), pageTemplate, pageTemplate)
			var openedFiles []*os.File
			var attemptedPages []string
			archive.createFile = func(path string) (*os.File, error) {
				page := filepath.Base(path)
				attemptedPages = append(attemptedPages, page)
				flags := os.O_CREATE | os.O_TRUNC | os.O_RDWR
				if page == test.failedPage {
					flags = os.O_CREATE | os.O_RDONLY
				}
				file, err := os.OpenFile(path, flags, 0600)
				if err == nil {
					openedFiles = append(openedFiles, file)
					t.Cleanup(func() { _ = file.Close() })
				}
				return file, err
			}
			data := &models.OverviewTemplateData{
				DigestSlug:    "daily",
				GeneratedDate: time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
				PrimaryGroups: []*models.PrimaryGroupDigestData{{Slug: "first"}, {Slug: "second"}, {Slug: "third"}},
			}

			overview, groups, err := archive.MakeArchiveHTML(data, false)
			require.ErrorContains(t, err, test.wantError)
			var pathErr *os.PathError
			require.ErrorAs(t, err, &pathErr)
			require.Equal(t, "write", pathErr.Op)
			require.Nil(t, overview)
			require.Nil(t, groups)
			require.Equal(t, test.wantPages, attemptedPages)
			for _, file := range openedFiles {
				_, err := file.Stat()
				require.ErrorIs(t, err, os.ErrClosed, file.Name())
			}
		})
	}
}
