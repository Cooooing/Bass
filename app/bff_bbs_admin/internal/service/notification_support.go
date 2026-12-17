package service

import (
	"context"

	"common/pkg/apperror"
	"common/pkg/client/rpc"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/util"
	cerrors "common/proto/gen/common/errors/v1"
	platformv1 "common/proto/gen/platform/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/usecase"

	"github.com/samber/lo"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type NotificationAdminSupport struct {
	notifyClient   *rpc.NotifyClient
	accountUsecase *usecase.RbacAccountUsecase
}

func NewNotificationAdminSupport(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase) *NotificationAdminSupport {
	return &NotificationAdminSupport{notifyClient: notifyClient, accountUsecase: accountUsecase}
}

func (*NotificationAdminSupport) bridge(source proto.Message, target proto.Message) error {
	data, err := protojson.Marshal(source)
	if err != nil {
		return err
	}
	return protojson.Unmarshal(data, target)
}

func (*NotificationAdminSupport) operatorID(ctx context.Context) (int64, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil || user.ID <= 0 {
		return 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	return user.ID, nil
}

func (s *NotificationAdminSupport) accountNames(ctx context.Context, ids []int64) (map[int64]*model.RbacAccount, error) {
	return s.accountUsecase.MapAccounts(ctx, lo.Uniq(lo.Filter(ids, func(id int64, _ int) bool { return id > 0 })))
}

func (*NotificationAdminSupport) accountAvatarURLs(ctx context.Context, platformClient *rpc.PlatformClient, accounts map[int64]*model.RbacAccount) (map[int64]string, error) {
	assetIDs := lo.Uniq(lo.FilterMap(lo.Values(accounts), func(account *model.RbacAccount, _ int) (int64, bool) {
		if account == nil || account.AvatarAssetID == nil || *account.AvatarAssetID <= 0 {
			return 0, false
		}
		return *account.AvatarAssetID, true
	}))
	if len(assetIDs) == 0 {
		return map[int64]string{}, nil
	}
	result, err := platformClient.Asset.ResolvePublicAssets(ctx, &platformv1.ResolvePublicAssets_Req{AssetIds: assetIDs})
	if err != nil {
		return nil, err
	}
	return result.GetUrls(), nil
}
