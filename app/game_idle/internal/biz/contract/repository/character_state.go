package repository

import (
	"context"
)

// CharacterStateRepo 管理单角色运行时状态的串行执行和本地事务。
type CharacterStateRepo interface {
	Execute(ctx context.Context, characterID int64, operation CharacterStateOperation) error
	Begin(ctx context.Context, characterID int64) (CharacterStateTx, error)
	Clear(ctx context.Context, characterID int64) error
}

// CharacterStateOperation 是需要按角色串行执行的状态操作，同一角色不会并发进入该函数。
type CharacterStateOperation func(ctx context.Context) error
