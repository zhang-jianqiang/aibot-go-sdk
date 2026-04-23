package aibot

import (
	"github.com/zhang-jianqiang/aibot-go-sdk/crypto"
	"github.com/zhang-jianqiang/aibot-go-sdk/logger"
	"github.com/zhang-jianqiang/aibot-go-sdk/types"
	"github.com/zhang-jianqiang/aibot-go-sdk/utils"
	"github.com/zhang-jianqiang/aibot-go-sdk/wecomcrypto"
)

var DefaultLogger = logger.New("AiBotSDK")

func GenerateReqID(prefix string) string {
	return utils.GenerateReqID(prefix)
}

func GenerateRandomString(length int) string {
	return utils.GenerateRandomString(length)
}

func DecryptFile(data []byte, aesKey string) ([]byte, error) {
	return crypto.DecryptFile(data, aesKey)
}

func NewWecomCrypto(token, encodingAESKey, receiveID string) (*wecomcrypto.WecomCrypto, error) {
	return wecomcrypto.NewWecomCrypto(token, encodingAESKey, receiveID)
}

func DecodeEncodingAESKey(key string) ([]byte, error) {
	return wecomcrypto.DecodeEncodingAESKey(key)
}

type TemplateCard = types.TemplateCard
type WsFrame = types.WsFrame
type WsFrameHeaders = types.WsFrameHeaders
type StreamReplyBody = types.StreamReplyBody
type ReplyMsgItem = types.ReplyMsgItem
type ReplyFeedback = types.ReplyFeedback
type WelcomeTextReplyBody = types.WelcomeTextReplyBody
type WelcomeTemplateCardReplyBody = types.WelcomeTemplateCardReplyBody
type UploadMediaOptions = types.UploadMediaOptions
type UploadMediaFinishResult = types.UploadMediaFinishResult
type WeComMediaType = types.WeComMediaType
type WSClientOptions = types.WSClientOptions
type Logger = types.Logger

type MessageType = types.MessageType
type EventType = types.EventType
type TemplateCardType = types.TemplateCardType
type WsCmd = types.WsCmd

const (
	MessageTypeText                     = types.MessageTypeText
	MessageTypeImage                    = types.MessageTypeImage
	MessageTypeMixed                    = types.MessageTypeMixed
	MessageTypeVoice                    = types.MessageTypeVoice
	MessageTypeFile                     = types.MessageTypeFile
	MessageTypeVideo                    = types.MessageTypeVideo
	EventTypeEnterChat                  = types.EventTypeEnterChat
	EventTypeTemplateCardEvent          = types.EventTypeTemplateCardEvent
	EventTypeFeedbackEvent              = types.EventTypeFeedbackEvent
	TemplateCardTypeTextNotice          = types.TemplateCardTypeTextNotice
	TemplateCardTypeNewsNotice          = types.TemplateCardTypeNewsNotice
	TemplateCardTypeButtonInteraction   = types.TemplateCardTypeButtonInteraction
	TemplateCardTypeVoteInteraction     = types.TemplateCardTypeVoteInteraction
	TemplateCardTypeMultipleInteraction = types.TemplateCardTypeMultipleInteraction
	WeComMediaTypeFile                  = types.WeComMediaTypeFile
	WeComMediaTypeImage                 = types.WeComMediaTypeImage
	WeComMediaTypeVoice                 = types.WeComMediaTypeVoice
	WeComMediaTypeVideo                 = types.WeComMediaTypeVideo
)

const (
	WsCmdSubscribe         = types.WsCmdSubscribe
	WsCmdHeartbeat         = types.WsCmdHeartbeat
	WsCmdResponse          = types.WsCmdResponse
	WsCmdResponseWelcome   = types.WsCmdResponseWelcome
	WsCmdResponseUpdate    = types.WsCmdResponseUpdate
	WsCmdSendMsg           = types.WsCmdSendMsg
	WsCmdUploadMediaInit   = types.WsCmdUploadMediaInit
	WsCmdUploadMediaChunk  = types.WsCmdUploadMediaChunk
	WsCmdUploadMediaFinish = types.WsCmdUploadMediaFinish
)
