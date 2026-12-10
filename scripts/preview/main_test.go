package main

import (
	"testing"

	"miniflux-digest/internal/testutil"

	"github.com/stretchr/testify/require"
)

func TestPreviewDoesNotMarkEntriesReadOnRealClient(t *testing.T) {
	client := &PreviewMinifluxClient{
		RealClient: &testutil.MockMinifluxClient{
			MarkEntriesReadFunc: func([]int64) error {
				t.Fatal("preview must not forward mark-read to the real client")
				return nil
			},
		},
	}

	require.NoError(t, client.MarkEntriesRead([]int64{42}))
}
