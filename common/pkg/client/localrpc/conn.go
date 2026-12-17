package localrpc

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type Conn struct {
	methods map[string]method
	streams map[string]stream
}

type method struct {
	server  any
	handler grpc.MethodHandler
}

type stream struct {
	server any
	desc   grpc.StreamDesc
}

func NewConn() *Conn {
	return &Conn{
		methods: make(map[string]method),
		streams: make(map[string]stream),
	}
}

func (c *Conn) RegisterMatching(desc *grpc.ServiceDesc, server any) bool {
	serverType := reflect.TypeOf(server)
	if serverType == nil {
		return false
	}
	handlerType := reflect.TypeOf(desc.HandlerType)
	if handlerType == nil || handlerType.Kind() != reflect.Pointer {
		return false
	}
	if !serverType.Implements(handlerType.Elem()) {
		return false
	}
	c.RegisterService(desc, server)
	return true
}

func (c *Conn) RegisterService(desc *grpc.ServiceDesc, server any) {
	for _, m := range desc.Methods {
		fullMethod := fmt.Sprintf("/%s/%s", desc.ServiceName, m.MethodName)
		c.methods[fullMethod] = method{server: server, handler: m.Handler}
	}
	for _, s := range desc.Streams {
		fullMethod := fmt.Sprintf("/%s/%s", desc.ServiceName, s.StreamName)
		c.streams[fullMethod] = stream{server: server, desc: s}
	}
}

func (c *Conn) Invoke(ctx context.Context, name string, args any, reply any, _ ...grpc.CallOption) error {
	localMethod, ok := c.methods[name]
	if !ok {
		return status.Errorf(codes.Unimplemented, "local method %s not mounted", name)
	}
	req, ok := args.(proto.Message)
	if !ok {
		return status.Errorf(codes.InvalidArgument, "local method %s request is not proto message", name)
	}
	resp, ok := reply.(proto.Message)
	if !ok {
		return status.Errorf(codes.Internal, "local method %s response is not proto message", name)
	}

	out, err := localMethod.handler(localMethod.server, ctx, func(v any) error {
		dst, ok := v.(proto.Message)
		if !ok {
			return status.Errorf(codes.Internal, "local method %s decoder target is not proto message", name)
		}
		proto.Reset(dst)
		proto.Merge(dst, req)
		return nil
	}, nil)
	if err != nil {
		return err
	}
	msg, ok := out.(proto.Message)
	if !ok {
		return status.Errorf(codes.Internal, "local method %s returned non proto response", name)
	}
	proto.Reset(resp)
	proto.Merge(resp, msg)
	return nil
}

func (c *Conn) NewStream(ctx context.Context, _ *grpc.StreamDesc, name string, _ ...grpc.CallOption) (grpc.ClientStream, error) {
	localStream, ok := c.streams[name]
	if !ok {
		return nil, status.Errorf(codes.Unimplemented, "local stream %s not mounted", name)
	}
	pair := newStreamPair(ctx)
	go func() {
		err := localStream.desc.Handler(localStream.server, pair.server)
		state := pair.client.state
		state.mu.Lock()
		state.err = err
		state.mu.Unlock()
		state.doneOnce.Do(func() {
			close(state.serverToClient)
			close(state.done)
		})
	}()
	return pair.client, nil
}

type streamPair struct {
	client *clientStream
	server *serverStream
}

func newStreamPair(ctx context.Context) *streamPair {
	clientToServer := make(chan streamMessage, 1)
	serverToClient := make(chan streamMessage, 1)
	state := &streamState{
		ctx:            ctx,
		clientToServer: clientToServer,
		serverToClient: serverToClient,
		done:           make(chan struct{}),
	}
	return &streamPair{
		client: &clientStream{state: state},
		server: &serverStream{state: state},
	}
}

type streamState struct {
	ctx            context.Context
	clientToServer chan streamMessage
	serverToClient chan streamMessage
	done           chan struct{}
	doneOnce       sync.Once
	closeSendOnce  sync.Once
	mu             sync.Mutex
	header         metadata.MD
	trailer        metadata.MD
	err            error
	sendClosed     bool
}

type streamMessage struct {
	msg proto.Message
	err error
}

func (s *streamState) statusErr() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil {
		return io.EOF
	}
	return s.err
}

type clientStream struct {
	state *streamState
}

func (s *clientStream) Header() (metadata.MD, error) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	return s.state.header.Copy(), nil
}

func (s *clientStream) Trailer() metadata.MD {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	return s.state.trailer.Copy()
}

func (s *clientStream) CloseSend() error {
	s.state.closeSendOnce.Do(func() {
		s.state.mu.Lock()
		s.state.sendClosed = true
		s.state.mu.Unlock()
		close(s.state.clientToServer)
	})
	return nil
}

func (s *clientStream) Context() context.Context {
	return s.state.ctx
}

func (s *clientStream) SendMsg(m any) error {
	s.state.mu.Lock()
	sendClosed := s.state.sendClosed
	s.state.mu.Unlock()
	if sendClosed {
		return status.Error(codes.FailedPrecondition, "local stream send is closed")
	}
	msg, ok := m.(proto.Message)
	if !ok {
		return status.Error(codes.InvalidArgument, "local stream message is not proto message")
	}
	cloned := proto.Clone(msg)
	select {
	case <-s.state.done:
		return s.state.statusErr()
	case <-s.state.ctx.Done():
		return s.state.ctx.Err()
	case s.state.clientToServer <- streamMessage{msg: cloned}:
		return nil
	}
}

func (s *clientStream) RecvMsg(m any) error {
	select {
	case item, ok := <-s.state.serverToClient:
		if !ok {
			return s.state.statusErr()
		}
		if item.err != nil {
			return item.err
		}
		message, ok := m.(proto.Message)
		if !ok {
			return status.Error(codes.InvalidArgument, "local stream target is not proto message")
		}
		proto.Reset(message)
		proto.Merge(message, item.msg)
		return nil
	case <-s.state.ctx.Done():
		return s.state.ctx.Err()
	}
}

type serverStream struct {
	state *streamState
}

func (s *serverStream) SetHeader(md metadata.MD) error {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.header = metadata.Join(s.state.header, md)
	return nil
}

func (s *serverStream) SendHeader(md metadata.MD) error {
	return s.SetHeader(md)
}

func (s *serverStream) SetTrailer(md metadata.MD) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.trailer = metadata.Join(s.state.trailer, md)
}

func (s *serverStream) Context() context.Context {
	return s.state.ctx
}

func (s *serverStream) SendMsg(m any) error {
	msg, ok := m.(proto.Message)
	if !ok {
		return status.Error(codes.InvalidArgument, "local stream message is not proto message")
	}
	cloned := proto.Clone(msg)
	select {
	case <-s.state.done:
		return s.state.statusErr()
	case <-s.state.ctx.Done():
		return s.state.ctx.Err()
	case s.state.serverToClient <- streamMessage{msg: cloned}:
		return nil
	}
}

func (s *serverStream) RecvMsg(m any) error {
	select {
	case item, ok := <-s.state.clientToServer:
		if !ok {
			return io.EOF
		}
		if item.err != nil {
			return item.err
		}
		message, ok := m.(proto.Message)
		if !ok {
			return status.Error(codes.InvalidArgument, "local stream target is not proto message")
		}
		proto.Reset(message)
		proto.Merge(message, item.msg)
		return nil
	case <-s.state.ctx.Done():
		return s.state.ctx.Err()
	}
}
