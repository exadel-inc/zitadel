package id

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_metadataWebhookID(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{
			name: "response within limit",
			body: `{"id":"` + strings.Repeat("a", metadataWebhookMaxResponseSize-10) + `"}`,
		},
		{
			name:    "response exceeds limit",
			body:    strings.Repeat("a", metadataWebhookMaxResponseSize+1),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			jpath := "$.id"
			oldConfig := GeneratorConfig
			t.Cleanup(func() { GeneratorConfig = oldConfig })
			GeneratorConfig = &Config{Identification: Identification{Webhook: Webhook{Url: server.URL, JPath: &jpath}}}

			_, err := metadataWebhookID()
			if tt.wantErr {
				assert.ErrorContains(t, err, "exceeds the maximum size")
				return
			}
			require.NoError(t, err)
		})
	}
}
