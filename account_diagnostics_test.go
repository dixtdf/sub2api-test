//go:build unit

package service

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAccountDiagnosticsPayload(t *testing.T) {
	for _, tc := range []struct{ prompt, effort, want string }{
		{"", "", "hi"},
		{"pelican SVG animation", "high", "pelican SVG animation"},
	} {
		c, recorder := newTestContext()
		stream := "data: {\"type\":\"response.output_text.delta\",\"delta\":\"<svg></svg>\"}\n\ndata: {\"type\":\"response.completed\"}\n\n"
		up := &queuedHTTPUpstream{responses: []*http.Response{newJSONResponse(http.StatusOK, stream)}}
		svc := &AccountTestService{accountRepo: &openAIAccountTestRepo{}, httpUpstream: up}
		a := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Concurrency: 1, Credentials: map[string]any{"access_token": "fixture"}}
		err := svc.testOpenAIAccountConnection(c, a, "gpt-5.4", tc.prompt, "", AccountTestOptions{ReasoningEffort: tc.effort})
		require.NoError(t, err)
		require.Len(t, up.requests, 1)
		b, err := io.ReadAll(up.requests[0].Body)
		require.NoError(t, err)
		require.Equal(t, tc.want, gjson.GetBytes(b, "input.0.content.0.text").String())
		require.Equal(t, tc.effort, gjson.GetBytes(b, "reasoning.effort").String())
		require.False(t, gjson.GetBytes(b, "store").Bool())
		require.Contains(t, recorder.Body.String(), "test_complete")
	}
}
