package user

import (
	"context"

	"connectrpc.com/connect"

	"github.com/zitadel/zitadel/internal/api/grpc/metadata/v2"
	"github.com/zitadel/zitadel/internal/api/grpc/object/v2"
	"github.com/zitadel/zitadel/internal/api/grpc/user/v2/convert"
	"github.com/zitadel/zitadel/internal/domain"
	"github.com/zitadel/zitadel/internal/query"
	"github.com/zitadel/zitadel/pkg/grpc/user/v2"
)

func (s *Server) GetUserByID(ctx context.Context, req *connect.Request[user.GetUserByIDRequest]) (_ *connect.Response[user.GetUserByIDResponse], err error) {
	resp, err := s.query.GetUserByIDWithPermission(ctx, true, req.Msg.GetUserId(), s.checkPermission)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&user.GetUserByIDResponse{
		Details: object.DomainToDetailsPb(&domain.ObjectDetails{
			Sequence:      resp.Sequence,
			CreationDate:  resp.CreationDate,
			EventDate:     resp.ChangeDate,
			ResourceOwner: resp.ResourceOwner,
		}),
		User: convert.UserToPb(resp, s.assetAPIPrefix(ctx)),
	}), nil
}

func (s *Server) ListUsers(ctx context.Context, req *connect.Request[user.ListUsersRequest]) (*connect.Response[user.ListUsersResponse], error) {
	queries, err := convert.ListUsersRequestToModel(s.systemDefaults, req.Msg)
	if err != nil {
		return nil, err
	}
	res, err := s.query.SearchUsers(ctx, queries, s.checkPermission)
	if err != nil {
		return nil, err
	}
	users := convert.UsersToPb(res.Users, s.assetAPIPrefix(ctx))
	if req.Msg.GetIncludeMetadata() && len(users) > 0 {
		userIDs := make([]string, len(users))
		for i, u := range users {
			userIDs[i] = u.GetUserId()
		}
		// the users are already filtered by the permission check of the search,
		// so their metadata can be returned without an additional check
		md, err := s.query.SearchUserMetadataForUsers(ctx, false, userIDs, &query.UserMetadataSearchQueries{})
		if err != nil {
			return nil, err
		}
		addMetadataToUsers(users, md.Metadata)
	}
	return connect.NewResponse(&user.ListUsersResponse{
		Result:  users,
		Details: object.ToListDetails(res.SearchResponse),
	}), nil
}

func addMetadataToUsers(users []*user.User, md []*query.UserMetadata) {
	byUser := make(map[string][]*query.UserMetadata, len(users))
	for _, m := range md {
		byUser[m.UserID] = append(byUser[m.UserID], m)
	}
	for _, u := range users {
		u.Metadata = metadata.UserMetadataListToPb(byUser[u.GetUserId()])
	}
}
