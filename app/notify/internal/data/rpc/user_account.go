package rpc

import (
	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	userv1 "common/proto/gen/user/v1"
	"context"

	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/biz/model"
)

var _ contractrpc.UserAccountRepo = (*UserAccountRepo)(nil)

type UserAccountRepo struct {
	userClient *rpc.UserClient
}

func NewUserAccountRepo(
	userClient *rpc.UserClient,
) contractrpc.UserAccountRepo {
	return &UserAccountRepo{
		userClient: userClient,
	}
}

func (r *UserAccountRepo) MapAccounts(ctx context.Context, userIDs []int64) (map[int64]*model.UserAccount, error) {
	if len(userIDs) == 0 {
		return map[int64]*model.UserAccount{}, nil
	}
	reply, err := r.userClient.Account.MapAccounts(ctx, &userv1.MapAccounts_Req{
		Query: &userv1.MapAccounts_Req_AccountQuery{
			UserIds: userIDs,
		},
	})
	if err != nil {
		return nil, err
	}
	accounts := reply.GetAccounts()
	result := make(map[int64]*model.UserAccount, len(accounts))
	for userID, account := range accounts {
		basic := account.GetBasic()
		if basic == nil {
			continue
		}
		item := &model.UserAccount{
			ID:       userID,
			Name:     basic.GetName(),
			Nickname: basic.GetNickname(),
		}
		if contact := account.GetContact(); contact != nil {
			item.Email = contact.GetEmail()
			item.Phone = contact.GetPhone()
		}
		result[item.ID] = item
	}
	return result, nil
}

func (r *UserAccountRepo) MapAccountsByNames(ctx context.Context, names []string) (map[int64]*model.UserAccount, error) {
	if len(names) == 0 {
		return map[int64]*model.UserAccount{}, nil
	}
	reply, err := r.userClient.Account.MapAccounts(ctx, &userv1.MapAccounts_Req{
		Query: &userv1.MapAccounts_Req_AccountQuery{Names: names},
	})
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.UserAccount, len(reply.GetAccounts()))
	for userID, account := range reply.GetAccounts() {
		basic := account.GetBasic()
		if basic == nil {
			continue
		}
		result[userID] = &model.UserAccount{ID: userID, Name: basic.GetName(), Nickname: basic.GetNickname()}
	}
	return result, nil
}

func (r *UserAccountRepo) ListFollowerIDs(ctx context.Context, userID int64) ([]int64, error) {
	if userID == 0 {
		return []int64{}, nil
	}
	page := commonmodel.DefaultPage
	size := int64(500)
	userIDs := make([]int64, 0)
	for {
		reply, err := r.userClient.Relation.ListFollowersRelations(ctx, &userv1.ListFollowersRelations_Req{
			UserId: userID,
			Page: (&commonmodel.PageReq{
				Page: page,
				Size: size,
			}).ToProto(),
		})
		if err != nil {
			return nil, err
		}
		rows := reply.GetRows()
		for _, row := range rows {
			userIDs = append(userIDs, row.GetActorId())
		}
		pageResp := reply.GetPage()
		if pageResp == nil || len(rows) == 0 || pageResp.GetPage()*pageResp.GetSize() >= pageResp.GetTotal() {
			break
		}
		page++
	}
	return userIDs, nil
}

func (r *UserAccountRepo) MapRelationStatuses(ctx context.Context, userID int64, targetIDs []int64) (map[int64]*model.RelationStatus, error) {
	if userID <= 0 || len(targetIDs) == 0 {
		return map[int64]*model.RelationStatus{}, nil
	}
	reply, err := r.userClient.Relation.MapRelationStatuses(ctx, &userv1.MapRelationStatuses_Req{ActorId: userID, TargetIds: targetIDs})
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.RelationStatus, len(reply.GetStatuses()))
	for targetID, status := range reply.GetStatuses() {
		result[targetID] = &model.RelationStatus{Blocking: status.GetBlocking(), BlockedBy: status.GetBlockedBy()}
	}
	return result, nil
}
