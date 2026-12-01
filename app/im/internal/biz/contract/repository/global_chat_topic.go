package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"im/internal/biz/model"
)

// GlobalChatTopicRepo 管理全局聊天室话题设置事实。
type GlobalChatTopicRepo interface {
	Get(ctx context.Context, req *GlobalChatTopicReq) (*model.GlobalChatTopic, error)
	List(ctx context.Context, req *GlobalChatTopicReq) ([]*model.GlobalChatTopic, error)
	Map(ctx context.Context, req *GlobalChatTopicReq) (map[int64]*model.GlobalChatTopic, error)
	Page(ctx context.Context, req *GlobalChatTopicReq, page *commonmodel.PageReq) (*GlobalChatTopicPageResp, error)
	Count(ctx context.Context, req *GlobalChatTopicReq) (int, error)
	Exist(ctx context.Context, req *GlobalChatTopicReq) (bool, error)
	NextID(ctx context.Context) (int64, error)
	CreatePending(ctx context.Context, topic *model.GlobalChatTopic) (*model.GlobalChatTopic, error)
	Publish(ctx context.Context, topicID int64) (*model.GlobalChatTopic, error)
	Cancel(ctx context.Context, topicID int64) error
}

type GlobalChatTopicReq struct {
	ID                  *int64
	IDs                 []int64
	UserID              *int64
	PublishedOnly       bool
	LatestPublishedOnly bool
}

type GlobalChatTopicPageResp struct {
	Rows []*model.GlobalChatTopic
	Page *commonmodel.PageResp
}
