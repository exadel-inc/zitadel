package oidc

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/zitadel/zitadel/internal/query"
	"github.com/zitadel/zitadel/internal/zerrors"
)

func Test_idTokenLifetimeFromSettings(t *testing.T) {
	defaultLifetime := 12 * time.Hour
	dbErr := errors.New("db error")
	tests := []struct {
		name     string
		settings *query.OIDCSettings
		err      error
		want     time.Duration
		wantErr  error
	}{
		{
			name:     "instance settings",
			settings: &query.OIDCSettings{IdTokenLifetime: 24 * time.Hour},
			want:     24 * time.Hour,
		},
		{
			name: "no instance settings, server default",
			err:  zerrors.ThrowNotFound(nil, "QUERY-s9nlw", "Errors.OIDCSettings.NotFound"),
			want: defaultLifetime,
		},
		{
			name:    "query error",
			err:     dbErr,
			wantErr: dbErr,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := idTokenLifetimeFromSettings(tt.settings, tt.err, defaultLifetime)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}
