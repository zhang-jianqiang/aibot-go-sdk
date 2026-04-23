package types

// ========== Message Content Types ==========

type MessageFrom struct {
	Userid string `json:"userid"`
}

type TextContent struct {
	Content string `json:"content"`
}

type ImageContent struct {
	URL    string `json:"url"`
	AESKey string `json:"aeskey,omitempty"`
}

type VoiceContent struct {
	Content string `json:"content"`
}

type FileContent struct {
	URL    string `json:"url"`
	AESKey string `json:"aeskey,omitempty"`
}

type VideoContent struct {
	URL    string `json:"url"`
	AESKey string `json:"aeskey,omitempty"`
}

type MixedMsgItem struct {
	Msgtype string        `json:"msgtype"`
	Text    *TextContent  `json:"text,omitempty"`
	Image   *ImageContent `json:"image,omitempty"`
}

type MixedContent struct {
	MsgItem []MixedMsgItem `json:"msg_item"`
}

type QuoteContent struct {
	Msgtype string        `json:"msgtype"`
	Text    *TextContent  `json:"text,omitempty"`
	Image   *ImageContent `json:"image,omitempty"`
	Mixed   *MixedContent `json:"mixed,omitempty"`
	Voice   *VoiceContent `json:"voice,omitempty"`
	File    *FileContent  `json:"file,omitempty"`
	Video   *VideoContent `json:"video,omitempty"`
}

// ========== Base & Specific Messages ==========

type BaseMessage struct {
	Msgid       string        `json:"msgid"`
	Aibotid     string        `json:"aibotid"`
	Chatid      string        `json:"chatid,omitempty"`
	ChatType    string        `json:"chattype"`
	From        MessageFrom   `json:"from"`
	CreateTime  int64         `json:"create_time,omitempty"`
	ResponseURL string        `json:"response_url,omitempty"`
	Msgtype     string        `json:"msgtype"`
	Quote       *QuoteContent `json:"quote,omitempty"`
	Text        *TextContent  `json:"text,omitempty"`
	Image       *ImageContent `json:"image,omitempty"`
	Mixed       *MixedContent `json:"mixed,omitempty"`
	Voice       *VoiceContent `json:"voice,omitempty"`
	File        *FileContent  `json:"file,omitempty"`
	Video       *VideoContent `json:"video,omitempty"`
}

type TextMessage struct {
	BaseMessage
	Msgtype string      `json:"msgtype"`
	Text    TextContent `json:"text"`
}

type ImageMessage struct {
	BaseMessage
	Msgtype string       `json:"msgtype"`
	Image   ImageContent `json:"image"`
}

type MixedMessage struct {
	BaseMessage
	Msgtype string       `json:"msgtype"`
	Mixed   MixedContent `json:"mixed"`
}

type VoiceMessage struct {
	BaseMessage
	Msgtype string       `json:"msgtype"`
	Voice   VoiceContent `json:"voice"`
}

type FileMessage struct {
	BaseMessage
	Msgtype string      `json:"msgtype"`
	File    FileContent `json:"file"`
}

type VideoMessage struct {
	BaseMessage
	Msgtype string       `json:"msgtype"`
	Video   VideoContent `json:"video"`
}

// ========== Event Types ==========

type EventFrom struct {
	Userid string `json:"userid"`
	Corpid string `json:"corpid,omitempty"`
}

type EventContent any

type EnterChatEvent struct {
	EventType string `json:"eventtype"`
}

type TemplateCardEventData struct {
	EventType string `json:"eventtype"`
	EventKey  string `json:"event_key,omitempty"`
	TaskID    string `json:"task_id,omitempty"`
}

type FeedbackEventData struct {
	EventType string `json:"eventtype"`
}

type DisconnectedEventData struct {
	EventType string `json:"eventtype"`
}

type EventMessage struct {
	Msgid      string       `json:"msgid"`
	CreateTime int64        `json:"create_time"`
	Aibotid    string       `json:"aibotid"`
	Chatid     string       `json:"chatid,omitempty"`
	ChatType   string       `json:"chattype,omitempty"`
	From       EventFrom    `json:"from"`
	Msgtype    string       `json:"msgtype"`
	Event      EventContent `json:"event"`
}
