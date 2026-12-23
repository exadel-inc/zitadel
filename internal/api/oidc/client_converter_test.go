package oidc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
)

func Test_clientIDFromCredentials(t *testing.T) {
	tests := []struct {
		name          string
		cc            *op.ClientCredentials
		wantClientID  string
		wantAssertion bool
		wantErr       error
	}{
		{
			name:         "client id",
			cc:           &op.ClientCredentials{ClientID: "client"},
			wantClientID: "client",
		},
		{
			name:    "null byte in client id",
			cc:      &op.ClientCredentials{ClientID: "fuzz-client\x00evil"},
			wantErr: oidc.ErrInvalidClient(),
		},
		{
			name:    "invalid assertion",
			cc:      &op.ClientCredentials{ClientAssertion: "invalid"},
			wantErr: oidc.ErrInvalidClient(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clientID, assertion, err := clientIDFromCredentials(context.Background(), tt.cc)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantClientID, clientID)
			assert.Equal(t, tt.wantAssertion, assertion)
		})
	}
}
