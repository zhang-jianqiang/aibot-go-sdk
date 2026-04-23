package aibot

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/zhang-jianqiang/aibot-go-sdk/apiclient"
	"github.com/zhang-jianqiang/aibot-go-sdk/crypto"
	"github.com/zhang-jianqiang/aibot-go-sdk/handler"
	"github.com/zhang-jianqiang/aibot-go-sdk/types"
	"github.com/zhang-jianqiang/aibot-go-sdk/utils"
	"github.com/zhang-jianqiang/aibot-go-sdk/ws"
)

type WSClient struct {
	options    *types.WSClientOptions
	wsManager  *ws.WsConnectionManager
	msgHandler *handler.MessageHandler
	logger     types.Logger
	started    bool

	mu sync.RWMutex

	onConnected     func()
	onAuthenticated func()
	onDisconnected  func(reason string)
	onReconnecting  func(attempt int)
	onError         func(err error)
	eventHandlers   map[string][]eventHandler
}

func NewWSClient(options *types.WSClientOptions) *WSClient {
	options.SetDefaults()

	c := &WSClient{
		options:       options,
		logger:        options.Logger,
		eventHandlers: make(map[string][]eventHandler),
	}

	c.wsManager = ws.NewWsConnectionManager(
		c.logger,
		c.options.HeartbeatInterval,
		c.options.ReconnectInterval,
		c.options.MaxReconnectAttempts,
		c.options.WSUrl,
		c.options.MaxReplyQueueSize,
		c.options.MaxAuthFailureAttempts,
	)

	c.msgHandler = handler.NewMessageHandler(c.logger)

	extraParams := make(map[string]any)
	if c.options.Scene != nil {
		extraParams["scene"] = *c.options.Scene
	}
	if c.options.PlugVersion != nil {
		extraParams["plug_version"] = *c.options.PlugVersion
	}
	c.wsManager.SetCredentials(c.options.BotID, c.options.Secret, extraParams)

	c.setupWsEvents()

	return c
}

func (c *WSClient) setupWsEvents() {
	c.wsManager.SetOnConnected(func() {
		if c.onConnected != nil {
			c.onConnected()
		}
	})

	c.wsManager.SetOnAuthenticated(func() {
		c.logger.Info("Authenticated")
		if c.onAuthenticated != nil {
			c.onAuthenticated()
		}
	})

	c.wsManager.SetOnDisconnected(func(reason string) {
		if c.onDisconnected != nil {
			c.onDisconnected(reason)
		}
	})

	c.wsManager.SetOnServerDisconnect(func(reason string) {
		c.logger.Warn("Server disconnected this connection: " + reason)
		c.started = false
		if c.onDisconnected != nil {
			c.onDisconnected(reason)
		}
	})

	c.wsManager.SetOnReconnecting(func(attempt int) {
		if c.onReconnecting != nil {
			c.onReconnecting(attempt)
		}
	})

	c.wsManager.SetOnError(func(err error) {
		if c.onError != nil {
			c.onError(err)
		}
	})

	c.wsManager.SetOnMessage(func(frame types.WsFrame) {
		c.msgHandler.HandleFrame(frame, c)
	})
}

func (c *WSClient) Connect() *WSClient {
	if c.started {
		c.logger.Warn("Client already connected")
		return c
	}

	c.logger.Info("Establishing WebSocket connection...")
	c.started = true
	c.wsManager.Connect()
	return c
}

func (c *WSClient) Disconnect() {
	if !c.started {
		c.logger.Warn("Client not connected")
		return
	}

	c.logger.Info("Disconnecting...")
	c.started = false
	c.wsManager.Disconnect()
	c.logger.Info("Disconnected")
}

func (c *WSClient) On(event string, handler func(types.WsFrame)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch event {
	case "connected":
		c.onConnected = func() { handler(types.WsFrame{}) }
	case "authenticated":
		c.onAuthenticated = func() { handler(types.WsFrame{}) }
	case "disconnected":
		c.onDisconnected = func(reason string) { handler(types.WsFrame{}) }
	case "reconnecting":
		c.onReconnecting = func(attempt int) { handler(types.WsFrame{}) }
	case "error":
		c.onError = func(err error) { handler(types.WsFrame{}) }
	default:
		c.eventHandlers[event] = append(c.eventHandlers[event], eventHandler{handler: handler})
	}
}

func (c *WSClient) Emit(event string, args ...any) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	switch event {
	case "connected":
		if c.onConnected != nil {
			c.onConnected()
		}
		return
	case "authenticated":
		if c.onAuthenticated != nil {
			c.onAuthenticated()
		}
		return
	case "reconnecting":
		if len(args) > 0 {
			if attempt, ok := args[0].(int); ok && c.onReconnecting != nil {
				c.onReconnecting(attempt)
			}
		}
		return
	case "disconnected":
		if len(args) > 0 {
			if reason, ok := args[0].(string); ok && c.onDisconnected != nil {
				c.onDisconnected(reason)
			}
		}
		return
	case "error":
		if len(args) > 0 {
			if err, ok := args[0].(error); ok && c.onError != nil {
				c.onError(err)
			}
		}
		return
	}

	if handlers, ok := c.eventHandlers[event]; ok {
		var frame types.WsFrame
		if len(args) > 0 {
			frame, _ = args[0].(types.WsFrame)
		}
		for _, h := range handlers {
			h.handler(frame)
		}
	}
}

func (c *WSClient) reply(frame types.WsFrameHeaders, body any, cmd string) types.WsFrame {
	reqID := frame.ReqID
	if reqID == "" {
		reqID = utils.GenerateReqID(cmd)
	}
	ch := c.wsManager.SendReply(reqID, body, cmd)
	ack := <-ch
	return ack
}

func (c *WSClient) ReplyStream(frame types.WsFrameHeaders, streamID string, content string, finish bool, msgItem []types.ReplyMsgItem, feedback *types.ReplyFeedback) types.WsFrame {
	stream := map[string]any{
		"id":      streamID,
		"finish":  finish,
		"content": content,
	}

	if finish && len(msgItem) > 0 {
		items := make([]map[string]any, 0, len(msgItem))
		for _, item := range msgItem {
			mi := map[string]any{"msgtype": "image"}
			mi["image"] = map[string]any{"base64": item.Image.Base64, "md5": item.Image.MD5}
			items = append(items, mi)
		}
		stream["msg_item"] = items
	}

	if feedback != nil {
		stream["feedback"] = map[string]any{"id": feedback.ID}
	}

	body := map[string]any{
		"msgtype": "stream",
		"stream":  stream,
	}

	return c.reply(frame, body, string(types.WsCmdResponse))
}

func (c *WSClient) ReplyWelcome(frame types.WsFrameHeaders, welcomeBody any) types.WsFrame {
	return c.reply(frame, welcomeBody, string(types.WsCmdResponseWelcome))
}

func (c *WSClient) ReplyTemplateCard(frame types.WsFrameHeaders, templateCard types.TemplateCard, feedback *types.ReplyFeedback) types.WsFrame {
	card := templateCard
	if feedback != nil {
		card.Feedback = feedback
	}
	body := map[string]any{
		"msgtype":       "template_card",
		"template_card": card,
	}
	return c.reply(frame, body, string(types.WsCmdResponse))
}

func (c *WSClient) ReplyStreamWithCard(frame types.WsFrameHeaders, streamID string, content string, finish bool, options *StreamWithCardOptions) types.WsFrame {
	stream := map[string]any{
		"id":      streamID,
		"finish":  finish,
		"content": content,
	}

	if finish && options != nil && len(options.MsgItem) > 0 {
		items := make([]map[string]any, 0, len(options.MsgItem))
		for _, item := range options.MsgItem {
			mi := map[string]any{"msgtype": "image"}
			mi["image"] = map[string]any{"base64": item.Image.Base64, "md5": item.Image.MD5}
			items = append(items, mi)
		}
		stream["msg_item"] = items
	}

	if options != nil && options.StreamFeedback != nil {
		stream["feedback"] = map[string]any{"id": options.StreamFeedback.ID}
	}

	body := map[string]any{
		"msgtype": "stream_with_template_card",
		"stream":  stream,
	}

	if options != nil && options.TemplateCard != nil {
		card := options.TemplateCard
		if options.CardFeedback != nil {
			card.Feedback = options.CardFeedback
		}
		body["template_card"] = card
	}

	return c.reply(frame, body, string(types.WsCmdResponse))
}

func (c *WSClient) UpdateTemplateCard(frame types.WsFrameHeaders, templateCard types.TemplateCard, userids []string) types.WsFrame {
	body := map[string]any{
		"response_type": "update_template_card",
		"template_card": templateCard,
	}
	if len(userids) > 0 {
		body["userids"] = userids
	}
	return c.reply(frame, body, string(types.WsCmdResponseUpdate))
}

func (c *WSClient) SendMessage(chatid string, body any) types.WsFrame {
	reqID := utils.GenerateReqID(string(types.WsCmdSendMsg))
	fullBody := map[string]any{"chatid": chatid}

	if bodyMap, ok := body.(map[string]any); ok {
		for k, v := range bodyMap {
			fullBody[k] = v
		}
	}

	ch := c.wsManager.SendReply(reqID, fullBody, string(types.WsCmdSendMsg))
	ack := <-ch
	return ack
}

func (c *WSClient) SendMediaMessage(chatid string, mediaType types.WeComMediaType, mediaID string, videoOptions *VideoOptions) types.WsFrame {
	mediaContent := map[string]any{"media_id": mediaID}
	if mediaType == types.WeComMediaTypeVideo && videoOptions != nil {
		if videoOptions.Title != "" {
			mediaContent["title"] = videoOptions.Title
		}
		if videoOptions.Description != "" {
			mediaContent["description"] = videoOptions.Description
		}
	}
	body := map[string]any{
		"msgtype": string(mediaType),
	}
	body[string(mediaType)] = mediaContent
	return c.SendMessage(chatid, body)
}

func (c *WSClient) ReplyMedia(frame types.WsFrameHeaders, mediaType types.WeComMediaType, mediaID string, videoOptions *VideoOptions) types.WsFrame {
	mediaContent := map[string]any{"media_id": mediaID}
	if mediaType == types.WeComMediaTypeVideo && videoOptions != nil {
		if videoOptions.Title != "" {
			mediaContent["title"] = videoOptions.Title
		}
		if videoOptions.Description != "" {
			mediaContent["description"] = videoOptions.Description
		}
	}
	body := map[string]any{
		"msgtype": string(mediaType),
	}
	body[string(mediaType)] = mediaContent
	return c.reply(frame, body, string(types.WsCmdResponse))
}

func (c *WSClient) UploadMedia(fileData []byte, options types.UploadMediaOptions) (types.UploadMediaFinishResult, error) {
	chunkSize := 512 * 1024
	totalSize := len(fileData)
	totalChunks := (totalSize + chunkSize - 1) / chunkSize

	if totalChunks > 100 {
		return types.UploadMediaFinishResult{}, fmt.Errorf("file too large: %d chunks exceeds maximum of 100 chunks", totalChunks)
	}

	md5Hash := md5.Sum(fileData)
	md5Hex := fmt.Sprintf("%x", md5Hash)

	c.logger.Info(fmt.Sprintf("Uploading media: type=%s filename=%s size=%d chunks=%d", options.Type, options.Filename, totalSize, totalChunks))

	// Step 1: init
	initReqID := utils.GenerateReqID(string(types.WsCmdUploadMediaInit))
	initBody := map[string]any{
		"type":         string(options.Type),
		"filename":     options.Filename,
		"total_size":   totalSize,
		"total_chunks": totalChunks,
		"md5":          md5Hex,
	}
	initCh := c.wsManager.SendReply(initReqID, initBody, string(types.WsCmdUploadMediaInit))
	initResult := <-initCh

	var initResp map[string]any
	json.Unmarshal(initResult.Body, &initResp)
	uploadID, _ := initResp["upload_id"].(string)
	if uploadID == "" {
		return types.UploadMediaFinishResult{}, fmt.Errorf("upload init failed: no upload_id returned")
	}

	c.logger.Info("Upload init success: upload_id=" + uploadID)

	// Step 2: upload chunks
	maxConcurrency := 2
	if totalChunks <= 4 {
		maxConcurrency = totalChunks
	} else if totalChunks <= 10 {
		maxConcurrency = 3
	}

	uploadChunk := func(chunkIndex int) error {
		start := chunkIndex * chunkSize
		end := start + chunkSize
		if end > totalSize {
			end = totalSize
		}
		chunk := fileData[start:end]
		base64Data := base64.StdEncoding.EncodeToString(chunk)

		chunkReqID := utils.GenerateReqID(string(types.WsCmdUploadMediaChunk))
		chunkBody := map[string]any{
			"upload_id":   uploadID,
			"chunk_index": chunkIndex + 1,
			"base64_data": base64Data,
		}

		maxRetries := 2
		for attempt := 0; attempt <= maxRetries; attempt++ {
			ch := c.wsManager.SendReply(chunkReqID, chunkBody, string(types.WsCmdUploadMediaChunk))
			result := <-ch
			if result.Errcode == 0 {
				c.logger.Debug(fmt.Sprintf("Uploaded chunk %d/%d", chunkIndex+1, totalChunks))
				return nil
			}
			if attempt < maxRetries {
				c.logger.Warn(fmt.Sprintf("Chunk %d upload failed (attempt %d), retrying...", chunkIndex, attempt+1))
			}
		}
		return fmt.Errorf("chunk %d upload failed after %d attempts", chunkIndex, maxRetries+1)
	}

	var (
		errs   []error
		errsMu sync.Mutex
	)
	if totalChunks <= 1 {
		if err := uploadChunk(0); err != nil {
			return types.UploadMediaFinishResult{}, err
		}
	} else {
		sem := make(chan struct{}, maxConcurrency)
		var wg sync.WaitGroup
		for i := 0; i < totalChunks; i++ {
			wg.Add(1)
			go func(idx int) {
				sem <- struct{}{}
				defer func() { <-sem }()
				defer wg.Done()
				if err := uploadChunk(idx); err != nil {
					errsMu.Lock()
					errs = append(errs, err)
					errsMu.Unlock()
				}
			}(i)
		}
		wg.Wait()

		if len(errs) > 0 {
			return types.UploadMediaFinishResult{}, fmt.Errorf("upload failed: %s", errs[0].Error())
		}
	}

	// Step 3: finish
	c.logger.Info(fmt.Sprintf("All %d chunks uploaded, finishing...", totalChunks))
	finishReqID := utils.GenerateReqID(string(types.WsCmdUploadMediaFinish))
	finishBody := map[string]any{"upload_id": uploadID}
	finishCh := c.wsManager.SendReply(finishReqID, finishBody, string(types.WsCmdUploadMediaFinish))
	finishResult := <-finishCh

	var finishResp map[string]any
	json.Unmarshal(finishResult.Body, &finishResp)
	mediaID, _ := finishResp["media_id"].(string)
	if mediaID == "" {
		return types.UploadMediaFinishResult{}, fmt.Errorf("upload finish failed: no media_id returned")
	}

	c.logger.Info(fmt.Sprintf("Upload complete: media_id=%s", mediaID))

	result := types.UploadMediaFinishResult{
		Type:    options.Type,
		MediaID: mediaID,
	}
	if createdAt, ok := finishResp["created_at"].(string); ok {
		result.CreatedAt = createdAt
	}

	return result, nil
}

func (c *WSClient) DownloadFile(fileURL string, aesKey string) ([]byte, string, error) {
	c.logger.Info("Downloading and decrypting file...")

	apiClient := apiclient.NewWeComApiClient(c.logger, c.options.RequestTimeout)
	data, filename, err := apiClient.DownloadFileRaw(fileURL)
	if err != nil {
		c.logger.Error("File download failed: " + err.Error())
		return nil, "", err
	}

	if aesKey == "" {
		c.logger.Warn("No aesKey provided, returning raw file data")
		return data, filename, nil
	}

	decrypted, err := crypto.DecryptFile(data, aesKey)
	if err != nil {
		c.logger.Error("File decrypt failed: " + err.Error())
		return nil, "", err
	}

	c.logger.Info("File downloaded and decrypted successfully")
	return decrypted, filename, nil
}

func (c *WSClient) HasPendingReplyAck(frame types.WsFrameHeaders) bool {
	reqID := frame.ReqID
	if reqID == "" {
		return false
	}
	return c.wsManager.HasPendingAck(reqID)
}

func (c *WSClient) ReplyStreamNonBlocking(frame types.WsFrameHeaders, streamID string, content string, finish bool, msgItem []types.ReplyMsgItem, feedback *types.ReplyFeedback) (types.WsFrame, bool) {
	if !finish && c.HasPendingReplyAck(frame) {
		return types.WsFrame{}, true
	}
	return c.ReplyStream(frame, streamID, content, finish, msgItem, feedback), false
}

func (c *WSClient) IsConnected() bool {
	return c.wsManager.IsConnected()
}

func (c *WSClient) API() *apiclient.WeComApiClient {
	return apiclient.NewWeComApiClient(c.logger, c.options.RequestTimeout)
}

type StreamWithCardOptions struct {
	MsgItem        []types.ReplyMsgItem
	StreamFeedback *types.ReplyFeedback
	TemplateCard   *types.TemplateCard
	CardFeedback   *types.ReplyFeedback
}

type VideoOptions struct {
	Title       string
	Description string
}

type eventHandler struct {
	handler func(types.WsFrame)
}
