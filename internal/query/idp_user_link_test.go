package query

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"testing"

	sq "github.com/Masterminds/squirrel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zitadel/zitadel/internal/api/authz"
	"github.com/zitadel/zitadel/internal/domain"
)

func TestUser_idpLinksCheckPermission(t *testing.T) {
	type want struct {
		links []*IDPUserLink
	}
	type args struct {
		user  string
		links *IDPUserLinks
	}
	tests := []struct {
		name        string
		args        args
		want        want
		permissions []string
	}{
		{
			"permissions for all users",
			args{
				"none",
				&IDPUserLinks{
					Links: []*IDPUserLink{
						{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
					},
				},
			},
			want{
				links: []*IDPUserLink{
					{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
				},
			},
			[]string{"first", "second", "third"},
		},
		{
			"permissions for one user, first",
			args{
				"none",
				&IDPUserLinks{
					Links: []*IDPUserLink{
						{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
					},
				},
			},
			want{
				links: []*IDPUserLink{
					{UserID: "first"},
				},
			},
			[]string{"first"},
		},
		{
			"permissions for one user, second",
			args{
				"none",
				&IDPUserLinks{
					Links: []*IDPUserLink{
						{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
					},
				},
			},
			want{
				links: []*IDPUserLink{
					{UserID: "second"},
				},
			},
			[]string{"second"},
		},
		{
			"permissions for one user, third",
			args{
				"none",
				&IDPUserLinks{
					Links: []*IDPUserLink{
						{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
					},
				},
			},
			want{
				links: []*IDPUserLink{
					{UserID: "third"},
				},
			},
			[]string{"third"},
		},
		{
			"permissions for two users, first",
			args{
				"none",
				&IDPUserLinks{
					Links: []*IDPUserLink{
						{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
					},
				},
			},
			want{
				links: []*IDPUserLink{
					{UserID: "first"}, {UserID: "third"},
				},
			},
			[]string{"first", "third"},
		},
		{
			"permissions for two users, second",
			args{
				"none",
				&IDPUserLinks{
					Links: []*IDPUserLink{
						{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
					},
				},
			},
			want{
				links: []*IDPUserLink{
					{UserID: "second"}, {UserID: "third"},
				},
			},
			[]string{"second", "third"},
		},
		{
			"no permissions",
			args{
				"none",
				&IDPUserLinks{
					Links: []*IDPUserLink{
						{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
					},
				},
			},
			want{
				links: []*IDPUserLink{},
			},
			[]string{},
		},
		{
			"no permissions, self",
			args{
				"second",
				&IDPUserLinks{
					Links: []*IDPUserLink{
						{UserID: "first"}, {UserID: "second"}, {UserID: "third"},
					},
				},
			},
			want{
				links: []*IDPUserLink{{UserID: "second"}},
			},
			[]string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkPermission := func(ctx context.Context, permission, orgID, resourceID string) (err error) {
				if slices.Contains(tt.permissions, resourceID) {
					return nil
				}
				return errors.New("failed")
			}
			idpLinksCheckPermission(authz.SetCtxData(context.Background(), authz.CtxData{UserID: tt.args.user}), tt.args.links, checkPermission)
			require.Equal(t, tt.want.links, tt.args.links.Links)
		})
	}
}

var (
	idpUserLinksQuery = regexp.QuoteMeta(`SELECT projections.idp_user_links3.idp_id,` +
		` projections.idp_user_links3.user_id,` +
		` projections.idp_templates6.name,` +
		` projections.idp_user_links3.external_user_id,` +
		` projections.idp_user_links3.display_name,` +
		` projections.idp_templates6.type,` +
		` projections.idp_user_links3.resource_owner,` +
		` COUNT(*) OVER ()` +
		` FROM projections.idp_user_links3` +
		` LEFT JOIN projections.idp_templates6 ON projections.idp_user_links3.idp_id = projections.idp_templates6.id AND projections.idp_user_links3.instance_id = projections.idp_templates6.instance_id`)
	idpUserLinksCols = []string{
		"idp_id",
		"user_id",
		"name",
		"external_user_id",
		"display_name",
		"type",
		"resource_owner",
		"count",
	}
)

func Test_IDPUserLinkPrepares(t *testing.T) {
	type want struct {
		sqlExpectations sqlExpectation
		err             checkErr
	}
	tests := []struct {
		name    string
		prepare interface{}
		want    want
		object  interface{}
	}{
		{
			name:    "prepareIDPsQuery found",
			prepare: prepareIDPUserLinksQuery,
			want: want{
				sqlExpectations: mockQueries(
					idpUserLinksQuery,
					idpUserLinksCols,
					[][]driver.Value{
						{
							"idp-id",
							"user-id",
							"idp-name",
							"external-user-id",
							"display-name",
							domain.IDPTypeJWT,
							"ro",
						},
					},
				),
			},
			object: &IDPUserLinks{
				SearchResponse: SearchResponse{
					Count: 1,
				},
				Links: []*IDPUserLink{
					{
						IDPID:            "idp-id",
						UserID:           "user-id",
						IDPName:          "idp-name",
						ProvidedUserID:   "external-user-id",
						ProvidedUsername: "display-name",
						IDPType:          domain.IDPTypeJWT,
						ResourceOwner:    "ro",
					},
				},
			},
		},
		{
			name:    "prepareIDPsQuery no idp",
			prepare: prepareIDPUserLinksQuery,
			want: want{
				sqlExpectations: mockQueries(
					idpUserLinksQuery,
					idpUserLinksCols,
					[][]driver.Value{
						{
							"idp-id",
							"user-id",
							nil,
							"external-user-id",
							"display-name",
							nil,
							"ro",
						},
					},
				),
			},
			object: &IDPUserLinks{
				SearchResponse: SearchResponse{
					Count: 1,
				},
				Links: []*IDPUserLink{
					{
						IDPID:            "idp-id",
						UserID:           "user-id",
						IDPName:          "",
						ProvidedUserID:   "external-user-id",
						ProvidedUsername: "display-name",
						IDPType:          domain.IDPTypeUnspecified,
						ResourceOwner:    "ro",
					},
				},
			},
		},
		{
			name:    "prepareIDPsQuery sql err",
			prepare: prepareIDPUserLinksQuery,
			want: want{
				sqlExpectations: mockQueryErr(
					idpUserLinksQuery,
					sql.ErrConnDone,
				),
				err: func(err error) (error, bool) {
					if !errors.Is(err, sql.ErrConnDone) {
						return fmt.Errorf("err should be sql.ErrConnDone got: %w", err), false
					}
					return nil, true
				},
			},
			object: (*IDPUserLinks)(nil),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertPrepare(t, tt.prepare, tt.object, tt.want.sqlExpectations, tt.want.err)
		})
	}
}

func TestNewUserIDPLinkSearchQuery(t *testing.T) {
	tests := []struct {
		name                            string
		idpID, externalID, externalName string
		wantSQL                         string
		wantArgs                        []any
	}{
		{
			name:  "idp and external user id",
			idpID: "idp-id", externalID: "ext-id",
			wantSQL:  "SELECT id FROM users WHERE projections.users14.id IN ( SELECT projections.idp_user_links3.user_id FROM projections.idp_user_links3 WHERE projections.idp_user_links3.instance_id = projections.users14.instance_id AND projections.idp_user_links3.owner_removed = ? AND projections.idp_user_links3.idp_id = ? AND LOWER(projections.idp_user_links3.external_user_id) = ? )",
			wantArgs: []any{false, "idp-id", "ext-id"},
		},
		{
			name:  "idp and external user name",
			idpID: "idp-id", externalName: "user@external.com",
			wantSQL:  "SELECT id FROM users WHERE projections.users14.id IN ( SELECT projections.idp_user_links3.user_id FROM projections.idp_user_links3 WHERE projections.idp_user_links3.instance_id = projections.users14.instance_id AND projections.idp_user_links3.owner_removed = ? AND projections.idp_user_links3.idp_id = ? AND projections.idp_user_links3.display_name = ? )",
			wantArgs: []any{false, "idp-id", "user@external.com"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qry, err := NewUserIDPLinkSearchQuery(tt.idpID, tt.externalID, tt.externalName)
			require.NoError(t, err)
			gotSQL, gotArgs, err := qry.toQuery(sq.Select("id").From("users")).ToSql()
			require.NoError(t, err)
			assert.Equal(t, tt.wantSQL, gotSQL)
			assert.Equal(t, tt.wantArgs, gotArgs)
		})
	}
}
