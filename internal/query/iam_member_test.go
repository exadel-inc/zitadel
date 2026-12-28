package query

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zitadel/zitadel/internal/api/authz"
	"github.com/zitadel/zitadel/internal/database"
	db_mock "github.com/zitadel/zitadel/internal/database/mock"
	"github.com/zitadel/zitadel/internal/domain"
)

var (
	instanceMembersQuery = regexp.QuoteMeta("SELECT" +
		" members.creation_date" +
		", members.change_date" +
		", members.sequence" +
		", members.resource_owner" +
		", members.user_resource_owner" +
		", members.user_id" +
		", members.roles" +
		", projections.login_names3.login_name" +
		", projections.users14_humans.email" +
		", projections.users14_humans.first_name" +
		", projections.users14_humans.last_name" +
		", projections.users14_humans.display_name" +
		", projections.users14_machines.name" +
		", projections.users14_humans.avatar_key" +
		", projections.users14.type" +
		", COUNT(*) OVER () " +
		"FROM projections.instance_members4 AS members " +
		"LEFT JOIN projections.users14_humans " +
		"ON members.user_id = projections.users14_humans.user_id AND members.instance_id = projections.users14_humans.instance_id " +
		"LEFT JOIN projections.users14_machines " +
		"ON members.user_id = projections.users14_machines.user_id AND members.instance_id = projections.users14_machines.instance_id " +
		"LEFT JOIN projections.users14 " +
		"ON members.user_id = projections.users14.id AND members.instance_id = projections.users14.instance_id " +
		"LEFT JOIN projections.login_names3 " +
		"ON members.user_id = projections.login_names3.user_id AND members.instance_id = projections.login_names3.instance_id " +
		"WHERE projections.login_names3.is_primary = $1")
	instanceMembersColumns = []string{
		"creation_date",
		"change_date",
		"sequence",
		"resource_owner",
		"user_resource_owner",
		"user_id",
		"roles",
		"login_name",
		"email",
		"first_name",
		"last_name",
		"display_name",
		"name",
		"avatar_key",
		"type",
		"count",
	}
)

func Test_IAMMemberPrepares(t *testing.T) {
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
			name:    "prepareInstanceMembersQuery no result",
			prepare: prepareInstanceMembersQuery,
			want: want{
				sqlExpectations: mockQueries(
					instanceMembersQuery,
					nil,
					nil,
				),
			},
			object: &Members{
				Members: []*Member{},
			},
		},
		{
			name:    "prepareInstanceMembersQuery human found",
			prepare: prepareInstanceMembersQuery,
			want: want{
				sqlExpectations: mockQueries(
					instanceMembersQuery,
					instanceMembersColumns,
					[][]driver.Value{
						{
							testNow,
							testNow,
							uint64(20211206),
							"ro",
							"uro",
							"user-id",
							database.TextArray[string]{"role-1", "role-2"},
							"gigi@caos-ag.zitadel.ch",
							"gigi@caos.ch",
							"first-name",
							"last-name",
							"display name",
							nil,
							nil,
							domain.UserTypeHuman,
						},
					},
				),
			},
			object: &Members{
				SearchResponse: SearchResponse{
					Count: 1,
				},
				Members: []*Member{
					{
						CreationDate:       testNow,
						ChangeDate:         testNow,
						Sequence:           20211206,
						ResourceOwner:      "ro",
						UserResourceOwner:  "uro",
						UserID:             "user-id",
						Roles:              database.TextArray[string]{"role-1", "role-2"},
						PreferredLoginName: "gigi@caos-ag.zitadel.ch",
						Email:              "gigi@caos.ch",
						FirstName:          "first-name",
						LastName:           "last-name",
						DisplayName:        "display name",
						AvatarURL:          "",
						UserType:           domain.UserTypeHuman,
					},
				},
			},
		},
		{
			name:    "prepareInstanceMembersQuery machine found",
			prepare: prepareInstanceMembersQuery,
			want: want{
				sqlExpectations: mockQueries(
					instanceMembersQuery,
					instanceMembersColumns,
					[][]driver.Value{
						{
							testNow,
							testNow,
							uint64(20211206),
							"ro",
							"uro",
							"user-id",
							database.TextArray[string]{"role-1", "role-2"},
							"machine@caos-ag.zitadel.ch",
							nil,
							nil,
							nil,
							nil,
							"machine-name",
							nil,
							domain.UserTypeMachine,
						},
					},
				),
			},
			object: &Members{
				SearchResponse: SearchResponse{
					Count: 1,
				},
				Members: []*Member{
					{
						CreationDate:       testNow,
						ChangeDate:         testNow,
						Sequence:           20211206,
						ResourceOwner:      "ro",
						UserResourceOwner:  "uro",
						UserID:             "user-id",
						Roles:              database.TextArray[string]{"role-1", "role-2"},
						PreferredLoginName: "machine@caos-ag.zitadel.ch",
						Email:              "",
						FirstName:          "",
						LastName:           "",
						DisplayName:        "machine-name",
						AvatarURL:          "",
						UserType:           domain.UserTypeMachine,
					},
				},
			},
		},
		{
			name:    "prepareIAMMembersQuery multiple users",
			prepare: prepareInstanceMembersQuery,
			want: want{
				sqlExpectations: mockQueries(
					instanceMembersQuery,
					instanceMembersColumns,
					[][]driver.Value{
						{
							testNow,
							testNow,
							uint64(20211206),
							"ro",
							"uro",
							"user-id-1",
							database.TextArray[string]{"role-1", "role-2"},
							"gigi@caos-ag.zitadel.ch",
							"gigi@caos.ch",
							"first-name",
							"last-name",
							"display name",
							nil,
							nil,
							domain.UserTypeHuman,
						},
						{
							testNow,
							testNow,
							uint64(20211206),
							"ro",
							"uro",
							"user-id-2",
							database.TextArray[string]{"role-1", "role-2"},
							"machine@caos-ag.zitadel.ch",
							nil,
							nil,
							nil,
							nil,
							"machine-name",
							nil,
							domain.UserTypeMachine,
						},
					},
				),
			},
			object: &Members{
				SearchResponse: SearchResponse{
					Count: 2,
				},
				Members: []*Member{
					{
						CreationDate:       testNow,
						ChangeDate:         testNow,
						Sequence:           20211206,
						ResourceOwner:      "ro",
						UserResourceOwner:  "uro",
						UserID:             "user-id-1",
						Roles:              database.TextArray[string]{"role-1", "role-2"},
						PreferredLoginName: "gigi@caos-ag.zitadel.ch",
						Email:              "gigi@caos.ch",
						FirstName:          "first-name",
						LastName:           "last-name",
						DisplayName:        "display name",
						AvatarURL:          "",
						UserType:           domain.UserTypeHuman,
					},
					{
						CreationDate:       testNow,
						ChangeDate:         testNow,
						Sequence:           20211206,
						ResourceOwner:      "ro",
						UserResourceOwner:  "uro",
						UserID:             "user-id-2",
						Roles:              database.TextArray[string]{"role-1", "role-2"},
						PreferredLoginName: "machine@caos-ag.zitadel.ch",
						Email:              "",
						FirstName:          "",
						LastName:           "",
						DisplayName:        "machine-name",
						AvatarURL:          "",
						UserType:           domain.UserTypeMachine,
					},
				},
			},
		},
		{
			name:    "prepareIAMMembersQuery sql err",
			prepare: prepareInstanceMembersQuery,
			want: want{
				sqlExpectations: mockQueryErr(
					instanceMembersQuery,
					sql.ErrConnDone,
				),
				err: func(err error) (error, bool) {
					if !errors.Is(err, sql.ErrConnDone) {
						return fmt.Errorf("err should be sql.ErrConnDone got: %w", err), false
					}
					return nil, true
				},
			},
			object: (*IAMMembership)(nil),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertPrepare(t, tt.prepare, tt.object, tt.want.sqlExpectations, tt.want.err)
		})
	}
}

func TestQueries_IAMMembers_SystemAPIUsers(t *testing.T) {
	systemAPIUsers := map[string]*authz.SystemAPIUser{
		"default-system-user": {},
		"instance-user": {Memberships: authz.Memberships{
			{MemberType: authz.MemberTypeIAM, AggregateID: "instance-id", Roles: []string{"IAM_OWNER"}},
			{MemberType: authz.MemberTypeOrganization, AggregateID: "org-id", Roles: []string{"ORG_OWNER"}},
		}},
		"other-instance-user": {Memberships: authz.Memberships{
			{MemberType: authz.MemberTypeIAM, AggregateID: "other-instance-id", Roles: []string{"IAM_OWNER"}},
		}},
	}
	defaultSystemMember := &Member{UserID: "default-system-user", PreferredLoginName: "default-system-user", DisplayName: "default-system-user", Roles: database.TextArray[string]{"SYSTEM_OWNER"}}
	instanceMember := &Member{UserID: "instance-user", PreferredLoginName: "instance-user", DisplayName: "instance-user", Roles: database.TextArray[string]{"IAM_OWNER"}}
	userIDQuery, err := NewMemberUserIDSearchQuery("instance-user")
	require.NoError(t, err)
	emailQuery, err := NewMemberEmailSearchQuery(TextEquals, "instance-user")
	require.NoError(t, err)

	tests := []struct {
		name  string
		query *IAMMembersQuery
		want  []*Member
	}{
		{
			name:  "system and instance memberships",
			query: &IAMMembersQuery{},
			want:  []*Member{defaultSystemMember, instanceMember},
		},
		{
			name:  "user id query",
			query: &IAMMembersQuery{MembersQuery: MembersQuery{Queries: []SearchQuery{userIDQuery}}},
			want:  []*Member{instanceMember},
		},
		{
			name:  "other query",
			query: &IAMMembersQuery{MembersQuery: MembersQuery{Queries: []SearchQuery{emailQuery}}},
			want:  []*Member{},
		},
		{
			name:  "offset",
			query: &IAMMembersQuery{MembersQuery: MembersQuery{SearchRequest: SearchRequest{Offset: 1}}},
			want:  []*Member{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, mock, err := sqlmock.New(sqlmock.ValueConverterOption(new(db_mock.TypeConverter)))
			require.NoError(t, err)
			mock.ExpectQuery("current_states").WillReturnRows(sqlmock.NewRows([]string{"event_date", "position", "last_updated"}))
			mock.ExpectQuery("instance_members4").WillReturnRows(sqlmock.NewRows(instanceMembersColumns))
			q := &Queries{
				client:         &database.DB{DB: client},
				systemAPIUsers: systemAPIUsers,
			}

			got, err := q.IAMMembers(authz.WithInstanceID(context.Background(), "instance-id"), tt.query)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Members)
			assert.Equal(t, uint64(len(tt.want)), got.Count)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
