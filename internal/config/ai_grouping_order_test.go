package config

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadAIGroupingOrder(t *testing.T) {
	t.Setenv("DIGEST_TEST_GROUPING_ORDER", AIGroupingStoryFirst)
	const base = `
miniflux:
  host: https://reader.example.test
  api_token: test-token
ai:
  api_key: test-key
digests:
  - title: Daily
    schedule: "@daily"
    view: %q
%s`
	tests := []struct {
		name    string
		view    string
		option  string
		want    string
		wantErr bool
	}{
		{name: "default for AI", view: "ai", want: AIGroupingTopicFirst},
		{name: "explicit topic first", view: "ai", option: "    ai_grouping_order: topic_first\n", want: AIGroupingTopicFirst},
		{name: "explicit story first", view: "ai", option: "    ai_grouping_order: story_first\n", want: AIGroupingStoryFirst},
		{name: "interpolated", view: "ai", option: "    ai_grouping_order: ${DIGEST_TEST_GROUPING_ORDER}\n", want: AIGroupingStoryFirst},
		{name: "non AI default", view: "date"},
		{name: "invalid value", view: "ai", option: "    ai_grouping_order: backwards\n", wantErr: true},
		{name: "not an AI digest", view: "category", option: "    ai_grouping_order: story_first\n", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg, err := loadInterpolationConfig(t, fmt.Sprintf(base, test.view, test.option))
			if test.wantErr {
				require.ErrorContains(t, err, "AIGroupingOrder")
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, cfg.Digests[0].AIGroupingOrder)
		})
	}
}
