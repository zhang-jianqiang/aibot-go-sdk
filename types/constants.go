package types

// ========== Enums & Constants ==========

type MessageType string

const (
	MessageTypeText   MessageType = "text"
	MessageTypeImage  MessageType = "image"
	MessageTypeMixed  MessageType = "mixed"
	MessageTypeVoice  MessageType = "voice"
	MessageTypeFile   MessageType = "file"
	MessageTypeVideo  MessageType = "video"
)

type EventType string

const (
	EventTypeEnterChat        EventType = "enter_chat"
	EventTypeTemplateCardEvent EventType = "template_card_event"
	EventTypeFeedbackEvent    EventType = "feedback_event"
	EventTypeDisconnected     EventType = "disconnected_event"
)

type TemplateCardType string

const (
	TemplateCardTypeTextNotice       TemplateCardType = "text_notice"
	TemplateCardTypeNewsNotice        TemplateCardType = "news_notice"
	TemplateCardTypeButtonInteraction TemplateCardType = "button_interaction"
	TemplateCardTypeVoteInteraction   TemplateCardType = "vote_interaction"
	TemplateCardTypeMultipleInteraction TemplateCardType = "multiple_interaction"
)

type WeComMediaType string

const (
	WeComMediaTypeFile  WeComMediaType = "file"
	WeComMediaTypeImage WeComMediaType = "image"
	WeComMediaTypeVoice WeComMediaType = "voice"
	WeComMediaTypeVideo WeComMediaType = "video"
)

// ========== WebSocket Commands ==========

type WsCmd string

const (
	WsCmdSubscribe      WsCmd = "aibot_subscribe"
	WsCmdHeartbeat      WsCmd = "ping"
	WsCmdResponse       WsCmd = "aibot_respond_msg"
	WsCmdResponseWelcome WsCmd = "aibot_respond_welcome_msg"
	WsCmdResponseUpdate  WsCmd = "aibot_respond_update_msg"
	WsCmdSendMsg        WsCmd = "aibot_send_msg"
	WsCmdUploadMediaInit   WsCmd = "aibot_upload_media_init"
	WsCmdUploadMediaChunk  WsCmd = "aibot_upload_media_chunk"
	WsCmdUploadMediaFinish WsCmd = "aibot_upload_media_finish"
	WsCmdCallback       WsCmd = "aibot_msg_callback"
	WsCmdEventCallback  WsCmd = "aibot_event_callback"
)

const DefaultWSUrl = "wss://openws.work.weixin.qq.com"
const DefaultHeartbeatInterval = 30000
const DefaultRequestTimeout = 10000
const DefaultReconnectInterval = 1000
const DefaultMaxReconnectAttempts = 10
const DefaultMaxAuthFailureAttempts = 5
const DefaultMaxReplyQueueSize = 500
const ReplyAckTimeout = 5000
const MaxChunkSize = 512 * 1024
const MaxChunks = 100
