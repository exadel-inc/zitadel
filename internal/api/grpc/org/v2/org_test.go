package org

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/muhlemmer/gu"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/zitadel/zitadel/internal/command"
	"github.com/zitadel/zitadel/internal/domain"
	"github.com/zitadel/zitadel/internal/query"
	"github.com/zitadel/zitadel/internal/zerrors"
	filter_pb "github.com/zitadel/zitadel/pkg/grpc/filter/v2"
	metadata_pb "github.com/zitadel/zitadel/pkg/grpc/metadata/v2"
	"github.com/zitadel/zitadel/pkg/grpc/object/v2"
	"github.com/zitadel/zitadel/pkg/grpc/org/v2"
	"github.com/zitadel/zitadel/pkg/grpc/user/v2"
)

func Test_addOrganizationRequestToCommand(t *testing.T) {
	type args struct {
		request *org.AddOrganizationRequest
	}
	tests := []struct {
		name    string
		args    args
		want    *command.OrgSetup
		wantErr error
	}{
		{
			name: "nil user",
			args: args{
				request: &org.AddOrganizationRequest{
					Name: "name",
					Admins: []*org.AddOrganizationRequest_Admin{
						{},
					},
				},
			},
			wantErr: zerrors.ThrowUnimplementedf(nil, "ORGv2-SD2r1", "userType oneOf %T in method AddOrganization not implemented", nil),
		},
		{
			name: "custom org ID",
			args: args{
				request: &org.AddOrganizationRequest{
					Name:  "custom org ID",
					OrgId: gu.Ptr("org-ID"),
				},
			},
			want: &command.OrgSetup{
				Name:         "custom org ID",
				CustomDomain: "",
				Admins:       []*command.OrgSetupAdmin{},
				OrgID:        "org-ID",
			},
		},
		{
			name: "custom organization ID",
			args: args{
				request: &org.AddOrganizationRequest{
					Name:           "custom org ID",
					OrganizationId: gu.Ptr("organization-ID"),
				},
			},
			want: &command.OrgSetup{
				Name:         "custom org ID",
				CustomDomain: "",
				Admins:       []*command.OrgSetupAdmin{},
				OrgID:        "organization-ID",
			},
		},
		{
			name: "custom organization ID (precedence over org ID)",
			args: args{
				request: &org.AddOrganizationRequest{
					Name:           "custom org ID",
					OrganizationId: gu.Ptr("organization-ID"),
					OrgId:          gu.Ptr("org-ID"), // will be ignored in favor of OrganizationId
				},
			},
			want: &command.OrgSetup{
				Name:         "custom org ID",
				CustomDomain: "",
				Admins:       []*command.OrgSetupAdmin{},
				OrgID:        "organization-ID",
			},
		},
		{
			name: "user ID",
			args: args{
				request: &org.AddOrganizationRequest{
					Name: "name",
					Admins: []*org.AddOrganizationRequest_Admin{
						{
							UserType: &org.AddOrganizationRequest_Admin_UserId{
								UserId: "userID",
							},
							Roles: nil,
						},
					},
				},
			},
			want: &command.OrgSetup{
				Name:         "name",
				CustomDomain: "",
				Admins: []*command.OrgSetupAdmin{
					{
						ID: "userID",
					},
				},
			},
		},
		{
			name: "human user",
			args: args{
				request: &org.AddOrganizationRequest{
					Name: "name",
					Admins: []*org.AddOrganizationRequest_Admin{
						{
							UserType: &org.AddOrganizationRequest_Admin_Human{
								Human: &user.AddHumanUserRequest{
									Profile: &user.SetHumanProfile{
										GivenName:  "firstname",
										FamilyName: "lastname",
									},
									Email: &user.SetHumanEmail{
										Email: "email@test.com",
									},
								},
							},
							Roles: nil,
						},
					},
				},
			},
			want: &command.OrgSetup{
				Name:         "name",
				CustomDomain: "",
				Admins: []*command.OrgSetupAdmin{
					{
						Human: &command.AddHuman{
							Username:  "email@test.com",
							FirstName: "firstname",
							LastName:  "lastname",
							Email: command.Email{
								Address: "email@test.com",
							},
							Metadata: make([]*command.AddMetadataEntry, 0),
							Links:    make([]*command.AddLink, 0),
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := addOrganizationRequestToCommand(tt.args.request)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_createdOrganizationToPb(t *testing.T) {
	now := time.Now()
	type args struct {
		createdOrg *command.CreatedOrg
	}
	tests := []struct {
		name    string
		args    args
		want    *connect.Response[org.AddOrganizationResponse]
		wantErr error
	}{
		{
			name: "human user with phone and email code",
			args: args{
				createdOrg: &command.CreatedOrg{
					ObjectDetails: &domain.ObjectDetails{
						Sequence:      1,
						EventDate:     now,
						ResourceOwner: "orgID",
					},
					OrgAdmins: []command.OrgAdmin{
						&command.CreatedOrgAdmin{
							ID:        "id",
							EmailCode: gu.Ptr("emailCode"),
							PhoneCode: gu.Ptr("phoneCode"),
						},
					},
				},
			},
			want: connect.NewResponse(&org.AddOrganizationResponse{
				Details: &object.Details{
					Sequence:      1,
					ChangeDate:    timestamppb.New(now),
					ResourceOwner: "orgID",
				},
				OrganizationId: "orgID",
				CreatedAdmins: []*org.AddOrganizationResponse_CreatedAdmin{
					{
						UserId:    "id",
						EmailCode: gu.Ptr("emailCode"),
						PhoneCode: gu.Ptr("phoneCode"),
					},
				},
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := createdOrganizationToPb(tt.args.createdOrg)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_orgQueriesToQuery(t *testing.T) {
	keyQuery, err := query.NewOrgMetadataKeySearchQuery("key", query.TextEquals)
	require.NoError(t, err)
	valueQuery, err := query.NewOrgMetadataValueSearchQuery([]byte("value"), query.BytesEquals)
	require.NoError(t, err)
	nameQuery, err := query.NewOrgNameSearchQuery(query.TextEquals, "name")
	require.NoError(t, err)
	keyOnly, err := query.NewOrgMetadataSearchQuery(keyQuery)
	require.NoError(t, err)
	keyAndValue, err := query.NewOrgMetadataSearchQuery(keyQuery, valueQuery)
	require.NoError(t, err)

	keyFilter := &org.SearchQuery{Query: &org.SearchQuery_MetadataKeyFilter{
		MetadataKeyFilter: &metadata_pb.MetadataKeyFilter{Key: "key", Method: filter_pb.TextFilterMethod_TEXT_FILTER_METHOD_EQUALS},
	}}
	valueFilter := &org.SearchQuery{Query: &org.SearchQuery_MetadataValueFilter{
		MetadataValueFilter: &metadata_pb.MetadataValueFilter{Value: []byte("value"), Method: filter_pb.ByteFilterMethod_BYTE_FILTER_METHOD_EQUALS},
	}}
	nameFilter := &org.SearchQuery{Query: &org.SearchQuery_NameQuery{
		NameQuery: &org.OrganizationNameQuery{Name: "name", Method: object.TextQueryMethod_TEXT_QUERY_METHOD_EQUALS},
	}}

	tests := []struct {
		name    string
		queries []*org.SearchQuery
		want    []query.SearchQuery
	}{
		{
			name:    "metadata key filter",
			queries: []*org.SearchQuery{keyFilter},
			want:    []query.SearchQuery{keyOnly},
		},
		{
			name:    "metadata key and value filter on same entry",
			queries: []*org.SearchQuery{keyFilter, nameFilter, valueFilter},
			want:    []query.SearchQuery{nameQuery, keyAndValue},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := orgQueriesToQuery(context.Background(), tt.queries)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
