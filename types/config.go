package types

type WSClientOptions struct {
	BotID                  string
	Secret                 string
	Scene                  *int
	PlugVersion            *string
	ReconnectInterval      int
	MaxReconnectAttempts   int
	MaxAuthFailureAttempts int
	HeartbeatInterval      int
	RequestTimeout         int
	WSUrl                  string
	WSOptions              any
	MaxReplyQueueSize      int
	Logger                 Logger
}

func (o *WSClientOptions) SetDefaults() {
	if o.ReconnectInterval == 0 {
		o.ReconnectInterval = DefaultReconnectInterval
	}
	if o.MaxReconnectAttempts == 0 {
		o.MaxReconnectAttempts = DefaultMaxReconnectAttempts
	}
	if o.MaxAuthFailureAttempts == 0 {
		o.MaxAuthFailureAttempts = DefaultMaxAuthFailureAttempts
	}
	if o.HeartbeatInterval == 0 {
		o.HeartbeatInterval = DefaultHeartbeatInterval
	}
	if o.RequestTimeout == 0 {
		o.RequestTimeout = DefaultRequestTimeout
	}
	if o.WSUrl == "" {
		o.WSUrl = DefaultWSUrl
	}
	if o.MaxReplyQueueSize == 0 {
		o.MaxReplyQueueSize = DefaultMaxReplyQueueSize
	}
	if o.Logger == nil {
		o.Logger = &DefaultLogger{}
	}
}
