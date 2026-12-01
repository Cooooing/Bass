package rpc

import (
	"common/pkg/client/rpc"
	gameidlev1 "common/proto/gen/game_idle/v1"
	"context"

	contractrpc "bff_game_idle/internal/biz/contract/rpc"

	"bff_game_idle/internal/biz/model"
)

var _ contractrpc.BackpackRepo = (*BackpackRepo)(nil)

type BackpackRepo struct {
	gameIdleClient *rpc.GameIdleClient
}

func NewBackpackRepo(
	gameIdleClient *rpc.GameIdleClient,
) contractrpc.BackpackRepo {
	return &BackpackRepo{
		gameIdleClient: gameIdleClient,
	}
}

func (r *BackpackRepo) Map(ctx context.Context, req *contractrpc.BackpackMapReq) (map[string]*model.CharacterItem, error) {
	reply, err := r.gameIdleClient.Backpack.GetBackpack(ctx, &gameidlev1.GetBackpack_Req{
		CharacterId: req.CharacterID,
		ItemIds:     req.ItemIDs,
	})
	if err != nil {
		return nil, err
	}
	rows := make(map[string]*model.CharacterItem, len(reply.GetRows()))
	for _, row := range reply.GetRows() {
		rows[row.GetItemId()] = &model.CharacterItem{
			ItemID:   row.GetItemId(),
			Quantity: row.GetQuantity(),
		}
	}
	return rows, nil
}
