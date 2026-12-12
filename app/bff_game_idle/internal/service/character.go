package service

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/util"
	bffgameidleenum "common/proto/gen/bff_game_idle/enum/v1"
	v1 "common/proto/gen/bff_game_idle/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	"bff_game_idle/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CharacterService struct {
	v1.UnimplementedCharacterServiceServer
	characterUsecase *usecase.CharacterUsecase
}

func NewCharacterService(
	characterUsecase *usecase.CharacterUsecase,
) *CharacterService {
	return &CharacterService{
		characterUsecase: characterUsecase,
	}
}

func (s *CharacterService) RegisterGrpc(*grpc.Server) {
}

func (s *CharacterService) RegisterHTTP(hs *http.Server) {
	v1.RegisterCharacterServiceHTTPServer(hs, s)
}

func (s *CharacterService) CreateCharacter(ctx context.Context, req *v1.CreateCharacter_Req) (*v1.CreateCharacter_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	row, err := s.characterUsecase.Create(ctx, &usecase.CreateCharacterReq{
		UserID: user.ID,
		Name:   req.GetName(),
	})
	if err != nil {
		return nil, err
	}
	character := &v1.Character{
		Id:                  row.ID,
		Name:                row.Name,
		Status:              bffgameidleenum.CharacterStatus(row.Status),
		Slot:                row.Slot,
		ActionQueueCapacity: row.ActionQueueCapacity,
		MaxOfflineSeconds:   row.MaxOfflineSeconds,
	}
	if row.CreatedAt != nil {
		character.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		character.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	if row.LastOfflineAt != nil {
		character.LastOfflineAt = timestamppb.New(*row.LastOfflineAt)
	}
	return &v1.CreateCharacter_Resp{Row: character}, nil
}

func (s *CharacterService) ListCharacter(ctx context.Context, req *v1.ListCharacter_Req) (*v1.ListCharacter_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	rows, err := s.characterUsecase.List(ctx, &usecase.ListCharacterReq{
		UserID: user.ID,
	})
	if err != nil {
		return nil, err
	}
	characters := make([]*v1.Character, 0, len(rows))
	for _, row := range rows {
		character := &v1.Character{
			Id:                  row.ID,
			Name:                row.Name,
			Status:              bffgameidleenum.CharacterStatus(row.Status),
			Slot:                row.Slot,
			ActionQueueCapacity: row.ActionQueueCapacity,
			MaxOfflineSeconds:   row.MaxOfflineSeconds,
		}
		if row.CreatedAt != nil {
			character.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		if row.UpdatedAt != nil {
			character.UpdatedAt = timestamppb.New(*row.UpdatedAt)
		}
		if row.LastOfflineAt != nil {
			character.LastOfflineAt = timestamppb.New(*row.LastOfflineAt)
		}
		characters = append(characters, character)
	}
	return &v1.ListCharacter_Resp{
		Rows: characters,
	}, nil
}
