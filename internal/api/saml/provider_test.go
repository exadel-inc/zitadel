package saml

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zitadel/saml/pkg/provider/xml"
)

func Test_redirectBindingDefaultEncoding(t *testing.T) {
	var buf bytes.Buffer
	w, err := flate.NewWriter(&buf, flate.DefaultCompression)
	require.NoError(t, err)
	_, err = w.Write([]byte(`<LogoutRequest xmlns="urn:oasis:names:tc:SAML:2.0:protocol" ID="id"><Issuer xmlns="urn:oasis:names:tc:SAML:2.0:assertion">sp</Issuer></LogoutRequest>`))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	deflated := base64.StdEncoding.EncodeToString(buf.Bytes())

	tests := []struct {
		name         string
		method       string
		query        url.Values
		wantEncoding string
	}{
		{
			name:         "redirect binding without encoding defaults to deflate",
			method:       http.MethodGet,
			query:        url.Values{"SAMLRequest": {deflated}, "RelayState": {"state"}},
			wantEncoding: xml.EncodingDeflate,
		},
		{
			name:         "explicit encoding is kept",
			method:       http.MethodGet,
			query:        url.Values{"SAMLRequest": {deflated}, "SAMLEncoding": {"other"}},
			wantEncoding: "other",
		},
		{
			name:         "post binding is untouched",
			method:       http.MethodPost,
			query:        url.Values{"SAMLRequest": {deflated}},
			wantEncoding: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/saml/v2/SLO?"+tt.query.Encode(), nil)
			var called bool
			redirectBindingDefaultEncoding(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				called = true
				require.NoError(t, r.ParseForm())
				assert.Equal(t, tt.wantEncoding, r.Form.Get("SAMLEncoding"))
				assert.Equal(t, tt.query.Get("RelayState"), r.Form.Get("RelayState"))
				if tt.wantEncoding == xml.EncodingDeflate {
					req, err := xml.DecodeLogoutRequest(r.Form.Get("SAMLEncoding"), r.Form.Get("SAMLRequest"))
					require.NoError(t, err)
					assert.Equal(t, "id", req.Id)
				}
			})).ServeHTTP(httptest.NewRecorder(), r)
			assert.True(t, called)
		})
	}
}
