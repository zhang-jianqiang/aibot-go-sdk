package handler

import (
	"encoding/json"

	"github.com/zhang-jianqiang/aibot-go-sdk/types"
)

type Emitter interface {
	On(event string, handler func(types.WsFrame))
	Emit(event string, args ...any)
}

type MessageHandler struct {
	logger types.Logger
}

func NewMessageHandler(logger types.Logger) *MessageHandler {
	return &MessageHandler{logger: logger}
}

func (h *MessageHandler) HandleFrame(frame types.WsFrame, emitter Emitter) {
	if len(frame.Body) == 0 {
		h.logger.Warn("Received invalid message format")
		return
	}

	if frame.Cmd == string(types.WsCmdEventCallback) {
		h.handleEventCallback(frame, emitter)
		return
	}

	h.handleMessageCallback(frame, emitter)
}

func (h *MessageHandler) handleMessageCallback(frame types.WsFrame, emitter Emitter) {
	emitter.Emit("message", frame)

	var body map[string]any
	if err := json.Unmarshal(frame.Body, &body); err != nil {
		return
	}

	msgtype, _ := body["msgtype"].(string)
	switch types.MessageType(msgtype) {
	case types.MessageTypeText:
		emitter.Emit("message.text", frame)
	case types.MessageTypeImage:
		emitter.Emit("message.image", frame)
	case types.MessageTypeMixed:
		emitter.Emit("message.mixed", frame)
	case types.MessageTypeVoice:
		emitter.Emit("message.voice", frame)
	case types.MessageTypeFile:
		emitter.Emit("message.file", frame)
	case types.MessageTypeVideo:
		emitter.Emit("message.video", frame)
	default:
		h.logger.Debug("Received unhandled message type: " + msgtype)
	}
}

func (h *MessageHandler) handleEventCallback(frame types.WsFrame, emitter Emitter) {
	emitter.Emit("event", frame)

	var body map[string]any
	if err := json.Unmarshal(frame.Body, &body); err != nil {
		return
	}

	eventData, ok := body["event"].(map[string]any)
	if !ok {
		h.logger.Debug("Received event callback without event data")
		return
	}

	eventType, _ := eventData["eventtype"].(string)
	if eventType != "" {
		emitter.Emit("event."+eventType, frame)
	}
}
