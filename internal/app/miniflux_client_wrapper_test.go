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
	miniflux "miniflux.app/v2/client"
)

func TestMinifluxClientWrapper_FeedIcon(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fmt.Fprintln(w, `{"data": "icon-data", "mime_type": "image/png"}`); err != nil {
			panic(err)
		}
	}))
	defer server.Close()

	client := miniflux.NewClient(server.URL, "test-token")
	wrapper := app.NewMinifluxClientWrapper(client)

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

	wrapper := app.NewMinifluxClientWrapper(miniflux.NewClient(server.URL, "test-token"))
	require.NoError(t, wrapper.MarkEntriesRead([]int64{17, 29}))
	assert.Equal(t, int32(1), calls.Load())
}

func TestMinifluxClientWrapper_MarkEntriesReadReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	wrapper := app.NewMinifluxClientWrapper(miniflux.NewClient(server.URL, "test-token"))
	require.Error(t, wrapper.MarkEntriesRead([]int64{17}))
}
