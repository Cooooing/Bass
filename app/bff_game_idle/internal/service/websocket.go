package service

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	stdhttp "net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"bff_game_idle/internal/biz/usecase"
	"bff_game_idle/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/gorilla/websocket"
)

type WebSocketService struct {
	logger           *slog.Logger
	webSocketUsecase *usecase.WebSocketUsecase
	upgrader         websocket.Upgrader
	path             string
	readLimit        int64
}

type WebSocketResponse struct {
	Type    enum.WebSocketMessageType `json:"type"`
	Payload any                       `json:"payload,omitempty"`
}

type WebSocketRequest struct {
	Type    enum.WebSocketMessageType `json:"type"`
	Payload json.RawMessage           `json:"payload,omitempty"`
}

func NewWebSocketService(
	logger *slog.Logger,
	webSocketUsecase *usecase.WebSocketUsecase,
) *WebSocketService {
	return &WebSocketService{
		logger:           logger,
		webSocketUsecase: webSocketUsecase,
		path:             "/ws",
		readLimit:        64 * 1024,
		upgrader: websocket.Upgrader{
			HandshakeTimeout: 5 * time.Second,
			CheckOrigin: func(*stdhttp.Request) bool {
				return true
			},
		},
	}
}

func (s *WebSocketService) RegisterGrpc(*grpc.Server) {
}

func (s *WebSocketService) RegisterHTTP(hs *http.Server) {
	hs.Handle(s.path, stdhttp.HandlerFunc(s.Handle))
	s.logger.Info("game idle bff websocket endpoint registered", slog.String(constant.LogFieldPath, s.path))
}

func (s *WebSocketService) Handle(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	ctx := r.Context()
	characterID, err := strconv.ParseInt(r.URL.Query().Get("character_id"), 10, 64)
	if err != nil {
		stdhttp.Error(w, err.Error(), stdhttp.StatusUnauthorized)
		return
	}
	ticketValue := r.URL.Query().Get("ticket")
	if ticketValue == "" {
		stdhttp.Error(w, "websocket ticket invalid", stdhttp.StatusUnauthorized)
		return
	}
	ticket, err := s.webSocketUsecase.ConsumeTicket(ctx, characterID, ticketValue)
	if err != nil {
		s.logger.Error("game idle bff websocket ticket check failed", constant.LogFieldErr, err)
		stdhttp.Error(w, err.Error(), stdhttp.StatusUnauthorized)
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Error("game idle bff websocket upgrade failed", constant.LogFieldErr, err)
		return
	}
	defer func() {
		if err := conn.Close(); err != nil {
			s.logger.Warn("game idle bff websocket close failed", constant.LogFieldErr, err)
		}
	}()

	connCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()

	var timeout atomic.Bool
	connection := s.webSocketUsecase.Connect(connCtx, characterID, ticket.Ticket)
	defer s.webSocketUsecase.Disconnect(connCtx, connection, timeout.Load())

	conn.SetReadLimit(s.readLimit)
	_ = conn.SetReadDeadline(time.Now().Add(s.webSocketUsecase.PingInterval(connCtx) + s.webSocketUsecase.WriteTimeout(connCtx)))
	conn.SetPongHandler(func(string) error {
		if sessionID, online := connection.OnlineSession(); online {
			if _, err := s.webSocketUsecase.Ping(connCtx, characterID, sessionID); err != nil {
				timeout.Store(true)
				cancel()
				return err
			}
		}
		_ = conn.SetReadDeadline(time.Now().Add(s.webSocketUsecase.PingInterval(connCtx) + s.webSocketUsecase.WriteTimeout(connCtx)))
		return nil
	})

	var pumps sync.WaitGroup
	pumps.Go(func() {
		s.writePump(connCtx, conn, connection, cancel, &timeout)
	})

	s.readPump(connCtx, conn, connection, cancel, &timeout)
	pumps.Wait()
}

func (s *WebSocketService) readPump(
	ctx context.Context,
	conn *websocket.Conn,
	connection *usecase.WebSocketConnection,
	cancel context.CancelFunc,
	timeout *atomic.Bool,
) {
	defer cancel()
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			if _, ok := errors.AsType[net.Error](err); ok {
				timeout.Store(true)
			}
			return
		}
		command := &WebSocketRequest{}
		if err := json.Unmarshal(data, command); err != nil {
			s.webSocketUsecase.SendCommandFailed(ctx, connection, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT))
			continue
		}
		s.webSocketUsecase.HandleCommand(ctx, connection, command.Type, command.Payload)
	}
}

func (s *WebSocketService) writePump(
	ctx context.Context,
	conn *websocket.Conn,
	connection *usecase.WebSocketConnection,
	cancel context.CancelFunc,
	timeout *atomic.Bool,
) {
	ticker := time.NewTicker(s.webSocketUsecase.PingInterval(ctx))
	defer ticker.Stop()
	defer func() {
		if err := conn.Close(); err != nil {
			s.logger.Warn("game idle bff websocket close failed", constant.LogFieldErr, err)
		}
	}()
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			return
		case <-connection.Closed:
			return
		case message, ok := <-connection.Messages:
			if !ok {
				return
			}
			if !message.SilentClose {
				_ = conn.SetWriteDeadline(time.Now().Add(s.webSocketUsecase.WriteTimeout(ctx)))
				if err := conn.WriteJSON(&WebSocketResponse{
					Type:    message.Type,
					Payload: message.Payload,
				}); err != nil {
					return
				}
			}
			if message.Close {
				_ = conn.SetWriteDeadline(time.Now().Add(s.webSocketUsecase.WriteTimeout(ctx)))
				_ = conn.WriteControl(
					websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
					time.Now().Add(s.webSocketUsecase.WriteTimeout(ctx)),
				)
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(s.webSocketUsecase.WriteTimeout(ctx)))
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(s.webSocketUsecase.WriteTimeout(ctx))); err != nil {
				timeout.Store(true)
				return
			}
		}
	}
}
