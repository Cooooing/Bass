package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	contractcache "realtime_hub/internal/biz/contract/cache"
	contractevent "realtime_hub/internal/biz/contract/event"

	"realtime_hub/internal/biz/model"
	"realtime_hub/internal/enum"

	"github.com/google/uuid"
)

type RealtimeUsecase struct {
	log      *slog.Logger
	registry contractcache.Registry
	control  contractevent.ControlPublisher
	mu       sync.RWMutex
	nodes    map[string]map[string]*nodeSession
}

type nodeSession struct {
	ctx      context.Context
	messages chan *model.NodeMessage
}

type ConnectionReq struct {
	NodeID       string
	Realm        string
	UserID       int64
	ConnectionID string
}

type PrivateChatMessageDeliveryReq struct {
	Realm       string
	SenderID    int64
	ReceiverID  int64
	MessageID   int64
	MessageType int32
	Content     string
	CreatedAt   time.Time
}

type GlobalChatMessageDeliveryReq struct {
	Realm       string
	MessageID   int64
	SenderID    int64
	MessageType int32
	Content     string
	CreatedAt   time.Time
}

type GlobalChatBarrageDeliveryReq struct {
	Realm     string
	BarrageID int64
	UserID    int64
	Content   string
	CreatedAt time.Time
}

type GlobalChatTopicDeliveryReq struct {
	Realm     string
	TopicID   int64
	UserID    int64
	Content   string
	CreatedAt time.Time
}

type DeliveryReq struct {
	Realm   string
	UserID  int64
	Kind    enum.DeliveryKind
	Payload model.DeliveryPayload
}

type CloseConnectionReq struct {
	Realm        string
	NodeID       string
	ConnectionID string
	Reason       string
}

func NewRealtimeUsecase(log *slog.Logger, registry contractcache.Registry, control contractevent.ControlPublisher) *RealtimeUsecase {
	return &RealtimeUsecase{log: log, registry: registry, control: control, nodes: map[string]map[string]*nodeSession{}}
}

func (u *RealtimeUsecase) OpenSession(ctx context.Context, nodeID string, group enum.NodeGroup, realms []string) (<-chan *model.NodeMessage, error) {
	if nodeID == "" || len(realms) == 0 {
		return nil, fmt.Errorf("node session is invalid")
	}
	if err := u.registry.RegisterNode(ctx, nodeID, group, realms); err != nil {
		return nil, err
	}
	session := &nodeSession{ctx: ctx, messages: make(chan *model.NodeMessage, 128)}
	u.mu.Lock()
	for _, realm := range realms {
		if u.nodes[realm] == nil {
			u.nodes[realm] = map[string]*nodeSession{}
		}
		u.nodes[realm][nodeID] = session
	}
	u.mu.Unlock()
	return session.messages, nil
}

func (u *RealtimeUsecase) CloseSession(ctx context.Context, nodeID string, realms []string) {
	_ = u.registry.RemoveNode(context.WithoutCancel(ctx), nodeID, realms)
	u.removeLocal(nodeID, realms)
}

func (u *RealtimeUsecase) RenewSession(ctx context.Context, nodeID string, group enum.NodeGroup, realms []string) error {
	valid, err := u.registry.RenewNode(ctx, nodeID, group, realms)
	if err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("node lease requires a new stream")
	}
	return nil
}

func (u *RealtimeUsecase) BindConnection(ctx context.Context, req *ConnectionReq) error {
	evicted, err := u.registry.BindConnection(ctx, req.NodeID, req.Realm, req.UserID, req.ConnectionID)
	if err != nil {
		return err
	}
	for _, connection := range evicted {
		if u.DeliverCloseConnection(ctx, &CloseConnectionReq{Realm: req.Realm, NodeID: connection.NodeID, ConnectionID: connection.ConnectionID, Reason: "connection limit exceeded"}) {
			continue
		}
		if err := u.control.PublishCloseConnection(ctx, req.Realm, connection.NodeID, connection.ConnectionID, "connection limit exceeded"); err != nil {
			u.log.WarnContext(ctx, "publish realtime close connection control failed", "realm", req.Realm, "node_id", connection.NodeID, "connection_id", connection.ConnectionID, "error", err)
		}
	}
	u.DeliverConnectionBound(ctx, req.Realm, req.NodeID, req.ConnectionID)
	return nil
}

func (u *RealtimeUsecase) UnbindConnection(ctx context.Context, req *ConnectionReq) error {
	return u.registry.UnbindConnection(ctx, req.NodeID, req.Realm, req.UserID, req.ConnectionID)
}

func (u *RealtimeUsecase) RenewConnection(ctx context.Context, req *ConnectionReq) error {
	return u.registry.RenewConnection(ctx, req.NodeID, req.Realm, req.UserID, req.ConnectionID)
}

func (u *RealtimeUsecase) QueryOnline(ctx context.Context, realm string, userIDs []int64) (map[int64]bool, error) {
	if realm == "" {
		return nil, fmt.Errorf("realtime realm is required")
	}
	return u.registry.QueryOnline(ctx, realm, userIDs)
}

func (u *RealtimeUsecase) ListOnlineUsers(ctx context.Context, realm string) ([]int64, error) {
	if realm == "" {
		return nil, fmt.Errorf("realtime realm is required")
	}
	return u.registry.ListOnlineUsers(ctx, realm)
}

func (u *RealtimeUsecase) IssueTicket(ctx context.Context, realm string, userID int64) (string, error) {
	ticket := uuid.NewString()
	return ticket, u.registry.IssueTicket(ctx, realm, ticket, userID)
}

func (u *RealtimeUsecase) ConsumeTicket(ctx context.Context, realm, ticket string) (int64, error) {
	return u.registry.ConsumeTicket(ctx, realm, ticket)
}

// DeliverNotification 将站内信变化路由到指定用户的本机 node stream。
func (u *RealtimeUsecase) DeliverNotification(ctx context.Context, realm string, userID, notificationID int64) error {
	return u.Deliver(ctx, &DeliveryReq{Realm: realm, UserID: userID, Kind: enum.DeliveryKindNotification, Payload: model.NotificationDelivery{NotificationID: notificationID}})
}

// DeliverPrivateChatMessage 将私聊变化路由到双方当前的所有本机连接。
func (u *RealtimeUsecase) DeliverPrivateChatMessage(ctx context.Context, req *PrivateChatMessageDeliveryReq) error {
	payload := model.PrivateChatMessageDelivery{MessageID: req.MessageID, SenderID: req.SenderID, ReceiverID: req.ReceiverID, MessageType: req.MessageType, Content: req.Content, CreatedAt: req.CreatedAt}
	if err := u.Deliver(ctx, &DeliveryReq{Realm: req.Realm, UserID: req.SenderID, Kind: enum.DeliveryKindPrivateChatMessage, Payload: payload}); err != nil {
		return err
	}
	if req.ReceiverID == req.SenderID {
		return nil
	}
	return u.Deliver(ctx, &DeliveryReq{Realm: req.Realm, UserID: req.ReceiverID, Kind: enum.DeliveryKindPrivateChatMessage, Payload: payload})
}

// DeliverGlobalChatMessage 将全局聊天室消息广播给实时域中的每个本机 node。
func (u *RealtimeUsecase) DeliverGlobalChatMessage(_ context.Context, req *GlobalChatMessageDeliveryReq) {
	message := &model.NodeMessage{Delivery: &model.Delivery{Kind: enum.DeliveryKindGlobalChatMessage, Payload: model.GlobalChatMessageDelivery{MessageID: req.MessageID, SenderID: req.SenderID, MessageType: req.MessageType, Content: req.Content, CreatedAt: req.CreatedAt}}}
	u.mu.RLock()
	defer u.mu.RUnlock()
	for _, node := range u.nodes[req.Realm] {
		select {
		case node.messages <- message:
		default:
		}
	}
}

// DeliverGlobalChatBarrage 将全局聊天室弹幕广播给实时域中的每个本机 node。
func (u *RealtimeUsecase) DeliverGlobalChatBarrage(_ context.Context, req *GlobalChatBarrageDeliveryReq) {
	message := &model.NodeMessage{Delivery: &model.Delivery{
		Kind: enum.DeliveryKindGlobalChatBarrage,
		Payload: model.GlobalChatBarrageDelivery{
			BarrageID: req.BarrageID,
			UserID:    req.UserID,
			Content:   req.Content,
			CreatedAt: req.CreatedAt,
		},
	}}
	u.mu.RLock()
	defer u.mu.RUnlock()
	for _, node := range u.nodes[req.Realm] {
		select {
		case node.messages <- message:
		default:
		}
	}
}

// DeliverGlobalChatTopic 将话题变化广播给实时域中的每个本机 node。
func (u *RealtimeUsecase) DeliverGlobalChatTopic(_ context.Context, req *GlobalChatTopicDeliveryReq) {
	message := &model.NodeMessage{Delivery: &model.Delivery{
		Kind: enum.DeliveryKindGlobalChatTopic,
		Payload: model.GlobalChatTopicDelivery{
			TopicID:   req.TopicID,
			UserID:    req.UserID,
			Content:   req.Content,
			CreatedAt: req.CreatedAt,
		},
	}}
	u.mu.RLock()
	defer u.mu.RUnlock()
	for _, node := range u.nodes[req.Realm] {
		select {
		case node.messages <- message:
		default:
		}
	}
}

func (u *RealtimeUsecase) Deliver(ctx context.Context, req *DeliveryReq) error {
	if req.Payload == nil {
		return fmt.Errorf("delivery payload is required")
	}
	nodeIDs, err := u.registry.UserNodes(ctx, req.Realm, req.UserID)
	if err != nil {
		return err
	}
	message := &model.NodeMessage{Delivery: &model.Delivery{UserID: req.UserID, Kind: req.Kind, Payload: req.Payload}}
	u.mu.RLock()
	defer u.mu.RUnlock()
	for _, nodeID := range nodeIDs {
		if node := u.nodes[req.Realm][nodeID]; node != nil {
			select {
			case node.messages <- message:
			default:
			}
		}
	}
	return nil
}

func (u *RealtimeUsecase) DeliverCloseConnection(ctx context.Context, req *CloseConnectionReq) bool {
	u.mu.RLock()
	node := u.nodes[req.Realm][req.NodeID]
	u.mu.RUnlock()
	if node == nil {
		return false
	}
	select {
	case node.messages <- &model.NodeMessage{CloseConnection: &model.CloseConnection{ConnectionID: req.ConnectionID, Reason: req.Reason}}:
		return true
	case <-ctx.Done():
	case <-node.ctx.Done():
	}
	return false
}

func (u *RealtimeUsecase) DeliverConnectionBound(ctx context.Context, realm, nodeID, connectionID string) {
	u.mu.RLock()
	node := u.nodes[realm][nodeID]
	u.mu.RUnlock()
	if node == nil {
		return
	}
	select {
	case node.messages <- &model.NodeMessage{ConnectionBound: &model.ConnectionBound{ConnectionID: connectionID}}:
	case <-ctx.Done():
	case <-node.ctx.Done():
	}
}

func (u *RealtimeUsecase) removeLocal(nodeID string, realms []string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, realm := range realms {
		delete(u.nodes[realm], nodeID)
	}
}
