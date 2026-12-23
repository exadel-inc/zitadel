package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zitadel/zitadel/internal/database/dialect"
	"github.com/zitadel/zitadel/internal/database/mock"
	"github.com/zitadel/zitadel/internal/zerrors"
)

func TestQueryJSONObject(t *testing.T) {
	type dst struct {
		A int `json:"a,omitempty"`
	}
	const (
		query = `select $1;`
		arg   = 1
	)

	tests := []struct {
		name    string
		mock    func(*testing.T) *mock.SQLMock
		want    *dst
		wantErr error
	}{
		{
			name: "tx error",
			mock: func(t *testing.T) *mock.SQLMock {
				return mock.NewSQLMock(t, mock.ExpectQuery("select $1;", mock.WithQueryErr(sql.ErrConnDone)))
			},
			wantErr: zerrors.ThrowInternal(sql.ErrConnDone, "DATAB-Oath6", "Errors.Internal"),
		},
		{
			name: "no rows",
			mock: func(t *testing.T) *mock.SQLMock {
				return mock.NewSQLMock(t,
					mock.ExpectQuery(query,
						mock.WithQueryArgs(arg),
						mock.WithQueryResult([]string{"json"}, [][]driver.Value{}),
					),
				)
			},
			wantErr: sql.ErrNoRows,
		},
		{
			name: "unmarshal error",
			mock: func(t *testing.T) *mock.SQLMock {
				return mock.NewSQLMock(t,
					mock.ExpectQuery(query,
						mock.WithQueryArgs(arg),
						mock.WithQueryResult([]string{"json"}, [][]driver.Value{{`~~~`}}),
					),
				)
			},
			wantErr: zerrors.ThrowInternal(nil, "DATAB-Vohs6", "Errors.Internal"),
		},
		{
			name: "success",
			mock: func(t *testing.T) *mock.SQLMock {
				return mock.NewSQLMock(t,
					mock.ExpectQuery(query,
						mock.WithQueryArgs(arg),
						mock.WithQueryResult([]string{"json"}, [][]driver.Value{{`{"a":1}`}}),
					),
				)
			},
			want: &dst{A: 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := tt.mock(t)
			defer mock.Assert(t)
			db := &DB{
				DB: mock.DB,
			}
			got, err := QueryJSONObject[dst](context.Background(), db, query, arg)
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDecodeHook_selectsDialect(t *testing.T) {
	cockroachDefaults := map[string]any{"Host": "localhost", "Port": 26257}
	tests := []struct {
		name   string
		config map[string]any
		want   dialect.DatabaseType
	}{
		{
			name: "postgres values set take precedence over cockroach defaults",
			config: map[string]any{
				"cockroach": cockroachDefaults,
				"postgres":  map[string]any{"DSN": "", "Host": "db", "User": map[string]any{"Username": nil}},
			},
			want: dialect.DatabaseTypePostgres,
		},
		{
			name: "cockroach used if postgres values are empty",
			config: map[string]any{
				"cockroach": cockroachDefaults,
				"postgres":  map[string]any{"DSN": "", "Host": nil, "User": map[string]any{"Username": nil}},
			},
			want: dialect.DatabaseTypeCockroach,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeHook(true)(reflect.ValueOf(tt.config), reflect.ValueOf(Config{}))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.(*Config).Type())
		})
	}
}
