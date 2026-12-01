package event

type WebSocketEventSubscription interface {
	Unsubscribe() error
}
