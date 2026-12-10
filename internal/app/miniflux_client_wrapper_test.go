package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"miniflux-digest/internal/app"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMinifluxClientWrapper_FeedIcon(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fmt.Fprintln(w, `{"data": "icon-data", "mime_type": "image/png"}`); err != nil {
			panic(err)
		}
	}))
	defer server.Close()

	wrapper := app.NewMinifluxClientWrapper(server.URL, "test-token")

	icon, err := wrapper.FeedIcon(1)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if icon.Data != "icon-data" {
		t.Errorf("Expected icon data 'icon-data', got '%s'", icon.Data)
	}
}

func TestMinifluxClientWrapper_MarkEntriesRead(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/v1/entries", r.URL.Path)
		var payload struct {
			EntryIDs []int64 `json:"entry_ids"`
			Status   string  `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode mark-read request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		assert.Equal(t, []int64{17, 29}, payload.EntryIDs)
		assert.Equal(t, "read", payload.Status)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	wrapper := app.NewMinifluxClientWrapper(server.URL, "test-token")
	require.NoError(t, wrapper.MarkEntriesRead([]int64{17, 29}))
	assert.Equal(t, int32(1), calls.Load())
}

func TestMinifluxClientWrapper_MarkEntriesReadReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	wrapper := app.NewMinifluxClientWrapper(server.URL, "test-token")
	require.Error(t, wrapper.MarkEntriesRead([]int64{17}))
}

func TestMinifluxClientWrapperUsesConfiguredPrefixForAPIAndReader(t *testing.T) {
	const prefix = "/team%2Fdocs/v1"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, prefix+"/v1/entries", r.URL.EscapedPath())
		assert.Equal(t, "test-token", r.Header.Get("X-Auth-Token"))
		response := `{"entries":[{"id":17,"feed_id":4,"url":"https://publisher.test/article"}]}`
		if r.URL.Query().Get("before_entry_id") == "17" {
			response = `{"entries":[]}`
		}
		if _, err := fmt.Fprintln(w, response); err != nil {
			t.Errorf("write unread page: %v", err)
		}
	}))
	defer server.Close()

	wrapper := app.NewMinifluxClientWrapper(server.URL+prefix+"/v1/", "test-token")
	entries, err := wrapper.GetAllUnreadEntries()
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, server.URL+prefix+"/feed/4/entry/17", entries[0].ReaderURL)
	assert.Equal(t, "https://publisher.test/article", entries[0].URL)
}
