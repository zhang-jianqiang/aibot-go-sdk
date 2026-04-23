package ws

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/zhang-jianqiang/aibot-go-sdk/types"
	"github.com/zhang-jianqiang/aibot-go-sdk/utils"
)

type pendingAck struct {
	Resolve func(types.WsFrame)
	Reject  func(any)
	Timer   *time.Timer
	Seq     int
}

type replyQueueItem struct {
	Frame    types.WsFrame
	ResultCh chan types.WsFrame
}

type WsConnectionManager struct {
	logger    types.Logger
	ws        *websocket.Conn
	wsURL     string
	connected bool

	botID           string
	botSecret       string
	extraAuthParams map[string]any

	heartbeatInterval      int
	reconnectBaseDelay     int
	maxReconnectAttempts   int
	maxAuthFailureAttempts int

	reconnectAttempts       int
	authFailureAttempts     int
	isManualClose           bool
	lastCloseWasAuthFailure bool

	missedPongCount   int
	maxMissedPong     int
	reconnectMaxDelay int

	reconnectTimer *time.Timer
	heartbeatTimer *time.Ticker

	replyQueues       map[string][]replyQueueItem
	pendingAcks       map[string]*pendingAck
	pendingAckSeq     int
	replyAckTimeout   int
	maxReplyQueueSize int

	mu sync.Mutex

	onConnected        func()
	onAuthenticated    func()
	onDisconnected     func(reason string)
	onMessage          func(frame types.WsFrame)
	onReconnecting     func(attempt int)
	onError            func(err error)
	onServerDisconnect func(reason string)
}

func NewWsConnectionManager(
	logger types.Logger,
	heartbeatInterval int,
	reconnectBaseDelay int,
	maxReconnectAttempts int,
	wsURL string,
	maxReplyQueueSize int,
	maxAuthFailureAttempts int,
) *WsConnectionManager {
	return &WsConnectionManager{
		logger:                 logger,
		heartbeatInterval:      heartbeatInterval,
		reconnectBaseDelay:     reconnectBaseDelay,
		maxReconnectAttempts:   maxReconnectAttempts,
		maxAuthFailureAttempts: maxAuthFailureAttempts,
		wsURL:                  wsURL,
		maxMissedPong:          2,
		reconnectMaxDelay:      30000,
		replyQueues:            make(map[string][]replyQueueItem),
		pendingAcks:            make(map[string]*pendingAck),
		replyAckTimeout:        5000,
		maxReplyQueueSize:      maxReplyQueueSize,
	}
}

func (m *WsConnectionManager) SetCredentials(botID, botSecret string, extraAuthParams map[string]any) {
	m.botID = botID
	m.botSecret = botSecret
	m.extraAuthParams = extraAuthParams
}

func (m *WsConnectionManager) SetOnConnected(fn func())              { m.onConnected = fn }
func (m *WsConnectionManager) SetOnAuthenticated(fn func())          { m.onAuthenticated = fn }
func (m *WsConnectionManager) SetOnDisconnected(fn func(string))     { m.onDisconnected = fn }
func (m *WsConnectionManager) SetOnMessage(fn func(types.WsFrame))   { m.onMessage = fn }
func (m *WsConnectionManager) SetOnReconnecting(fn func(int))        { m.onReconnecting = fn }
func (m *WsConnectionManager) SetOnError(fn func(error))             { m.onError = fn }
func (m *WsConnectionManager) SetOnServerDisconnect(fn func(string)) { m.onServerDisconnect = fn }

func (m *WsConnectionManager) Connect() {
	m.isManualClose = false

	if m.reconnectTimer != nil {
		m.reconnectTimer.Stop()
		m.reconnectTimer = nil
	}

	if m.ws != nil {
		m.ws.Close()
		m.ws = nil
	}

	m.logger.Info("Connecting to WebSocket: " + m.wsURL + "...")

	conn, _, err := websocket.DefaultDialer.Dial(m.wsURL, nil)
	if err != nil {
		m.logger.Error("Failed to create WebSocket connection: " + err.Error())
		m.onError(err)
		m.scheduleReconnect()
		return
	}

	m.ws = conn
	m.connected = true
	m.setupEventHandlers()
}

func (m *WsConnectionManager) setupEventHandlers() {
	m.ws.SetCloseHandler(func(code int, text string) error {
		m.logger.Warn(fmt.Sprintf("WebSocket closed: code=%d reason=%s", code, text))
		m.connected = false
		m.stopHeartbeat()
		m.clearPendingMessages("WebSocket closed")
		m.onDisconnected(text)
		if !m.isManualClose {
			m.scheduleReconnect()
		}
		return nil
	})

	m.ws.SetPongHandler(func(appData string) error {
		m.missedPongCount = 0
		return nil
	})

	go func() {
		for {
			_, data, err := m.ws.ReadMessage()
			if err != nil {
				if !errors.Is(err, websocket.ErrCloseSent) {
					m.logger.Error("WebSocket read error: " + err.Error())
				}
				return
			}

			var frame types.WsFrame
			if err := json.Unmarshal(data, &frame); err != nil {
				m.logger.Error("Failed to parse WebSocket message: " + err.Error())
				continue
			}

			m.handleFrame(frame)
		}
	}()

	m.onConnected()
	m.sendAuth()
}

func (m *WsConnectionManager) sendAuth() {
	reqID := utils.GenerateReqID(string(types.WsCmdSubscribe))
	authBody := map[string]any{
		"bot_id": m.botID,
		"secret": m.botSecret,
	}
	for k, v := range m.extraAuthParams {
		authBody[k] = v
	}

	bodyBytes, _ := json.Marshal(authBody)
	frame := types.WsFrame{
		Cmd:     string(types.WsCmdSubscribe),
		Headers: types.WsFrameHeaders{ReqID: reqID},
		Body:    bodyBytes,
	}

	m.send(frame)
	m.logger.Info("Auth frame sent")
}

func (m *WsConnectionManager) handleFrame(frame types.WsFrame) {
	cmd := frame.Cmd
	reqID := frame.Headers.ReqID

	if cmd == string(types.WsCmdCallback) {
		m.logger.Debug("[server -> plugin] cmd=" + cmd + " reqId=" + reqID)
		m.onMessage(frame)
		return
	}

	if cmd == string(types.WsCmdEventCallback) {
		var body map[string]any
		if err := json.Unmarshal(frame.Body, &body); err == nil {
			if eventData, ok := body["event"].(map[string]any); ok {
				if eventType, _ := eventData["eventtype"].(string); eventType == "disconnected_event" {
					m.logger.Warn("Received disconnected_event: a new connection has been established, this connection will be closed by server")
					m.onMessage(frame)
					m.stopHeartbeat()
					m.clearPendingMessages("Server disconnected due to new connection")
					m.isManualClose = true
					if m.onServerDisconnect != nil {
						m.onServerDisconnect("New connection established, server disconnected this connection")
					}
					if m.ws != nil {
						m.ws.Close()
						m.ws = nil
					}
					m.connected = false
					return
				}
			}
		}

		m.logger.Debug("[server -> plugin] cmd=" + cmd + " reqId=" + reqID)
		m.onMessage(frame)
		return
	}

	// Auth failure response
	if len(reqID) > 0 && cmd == "" && frame.Errcode != 0 {
		m.logger.Error(fmt.Sprintf("Authentication failed: errcode=%d errmsg=%s", frame.Errcode, frame.Errmsg))
		m.onError(errors.New("authentication failed: " + frame.Errmsg))
		m.lastCloseWasAuthFailure = true
		if m.ws != nil {
			m.ws.Close()
		}
		m.connected = false
		return
	}

	// Auth success
	if len(reqID) > 0 && hasPrefix(reqID, string(types.WsCmdSubscribe)) && frame.Errcode == 0 {
		m.logger.Info("Authentication successful")
		m.reconnectAttempts = 0
		m.authFailureAttempts = 0
		m.startHeartbeat()
		m.onAuthenticated()
		return
	}

	// Heartbeat response
	if len(reqID) > 0 && hasPrefix(reqID, string(types.WsCmdHeartbeat)) {
		if frame.Errcode != 0 {
			m.logger.Warn(fmt.Sprintf("Heartbeat ack error: errcode=%d", frame.Errcode))
		}
		m.missedPongCount = 0
		return
	}

	// Reply ack
	m.mu.Lock()
	if _, ok := m.pendingAcks[reqID]; ok {
		m.mu.Unlock()
		m.handleReplyAck(reqID, frame)
		return
	}
	m.mu.Unlock()

	m.logger.Warn("Received unknown frame: " + reqID)
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func (m *WsConnectionManager) startHeartbeat() {
	m.stopHeartbeat()
	m.heartbeatTimer = time.NewTicker(time.Duration(m.heartbeatInterval) * time.Millisecond)
	go func() {
		for range m.heartbeatTimer.C {
			m.sendHeartbeat()
		}
	}()
}

func (m *WsConnectionManager) stopHeartbeat() {
	if m.heartbeatTimer != nil {
		m.heartbeatTimer.Stop()
		m.heartbeatTimer = nil
	}
}

func (m *WsConnectionManager) sendHeartbeat() {
	if m.missedPongCount >= m.maxMissedPong {
		m.logger.Warn("No heartbeat ack received, connection considered dead")
		m.stopHeartbeat()
		if m.ws != nil {
			m.ws.Close()
		}
		m.connected = false
		return
	}

	m.missedPongCount++

	reqID := utils.GenerateReqID(string(types.WsCmdHeartbeat))
	frame := types.WsFrame{
		Cmd:     string(types.WsCmdHeartbeat),
		Headers: types.WsFrameHeaders{ReqID: reqID},
	}
	if err := m.send(frame); err != nil {
		m.logger.Error("Failed to send heartbeat: " + err.Error())
	}
}

func (m *WsConnectionManager) scheduleReconnect() {
	if m.lastCloseWasAuthFailure {
		if m.maxAuthFailureAttempts != -1 && m.authFailureAttempts >= m.maxAuthFailureAttempts {
			m.logger.Error("Max auth failure attempts reached, giving up")
			m.onError(&types.WSAuthFailureError{MaxAttempts: m.maxAuthFailureAttempts})
			return
		}
		m.authFailureAttempts++

		delay := min(m.reconnectBaseDelay*pow2(m.authFailureAttempts-1), m.reconnectMaxDelay)
		m.logger.Info(fmt.Sprintf("Auth failed, reconnecting in %dms (attempt %d/%d)...", delay, m.authFailureAttempts, m.maxAuthFailureAttempts))
		m.onReconnecting(m.authFailureAttempts)

		m.reconnectTimer = time.NewTimer(time.Duration(delay) * time.Millisecond)
		go func() {
			<-m.reconnectTimer.C
			if m.isManualClose {
				return
			}
			m.Connect()
		}()
	} else {
		if m.maxReconnectAttempts != -1 && m.reconnectAttempts >= m.maxReconnectAttempts {
			m.logger.Error("Max reconnect attempts reached, giving up")
			m.onError(&types.WSReconnectExhaustedError{MaxAttempts: m.maxReconnectAttempts})
			return
		}
		m.reconnectAttempts++

		delay := min(m.reconnectBaseDelay*pow2(m.reconnectAttempts-1), m.reconnectMaxDelay)
		m.logger.Info(fmt.Sprintf("Connection lost, reconnecting in %dms (attempt %d/%d)...", delay, m.reconnectAttempts, m.maxReconnectAttempts))
		m.onReconnecting(m.reconnectAttempts)

		m.reconnectTimer = time.NewTimer(time.Duration(delay) * time.Millisecond)
		go func() {
			<-m.reconnectTimer.C
			if m.isManualClose {
				return
			}
			m.Connect()
		}()
	}
}

func (m *WsConnectionManager) send(frame types.WsFrame) error {
	if m.ws == nil {
		return errors.New("websocket not connected")
	}
	data, err := json.Marshal(frame)
	if err != nil {
		return err
	}
	return m.ws.WriteMessage(websocket.TextMessage, data)
}

func (m *WsConnectionManager) SendReply(reqID string, body any, cmd string) chan types.WsFrame {
	resultCh := make(chan types.WsFrame, 1)

	bodyBytes, _ := json.Marshal(body)
	frame := types.WsFrame{
		Cmd:     cmd,
		Headers: types.WsFrameHeaders{ReqID: reqID},
		Body:    bodyBytes,
	}

	m.mu.Lock()
	if _, ok := m.replyQueues[reqID]; !ok {
		m.replyQueues[reqID] = []replyQueueItem{}
	}

	queue := m.replyQueues[reqID]
	if len(queue) >= m.maxReplyQueueSize {
		m.mu.Unlock()
		resultCh <- types.WsFrame{}
		return resultCh
	}

	m.replyQueues[reqID] = append(queue, replyQueueItem{Frame: frame, ResultCh: resultCh})
	shouldProcess := len(queue) == 0
	m.mu.Unlock()

	if shouldProcess {
		go m.processReplyQueue(reqID)
	}

	return resultCh
}

func (m *WsConnectionManager) processReplyQueue(reqID string) {
	m.mu.Lock()
	queue, ok := m.replyQueues[reqID]
	if !ok || len(queue) == 0 {
		delete(m.replyQueues, reqID)
		m.mu.Unlock()
		return
	}

	item := queue[0]
	frame := item.Frame
	if _, exists := m.pendingAcks[reqID]; exists {
		m.mu.Unlock()
		return
	}

	seq := m.pendingAckSeq
	m.pendingAckSeq++
	timer := time.NewTimer(time.Duration(m.replyAckTimeout) * time.Millisecond)
	m.pendingAcks[reqID] = &pendingAck{
		Resolve: func(ack types.WsFrame) { item.ResultCh <- ack },
		Reject:  func(e any) { item.ResultCh <- types.WsFrame{} },
		Timer:   timer,
		Seq:     seq,
	}
	m.mu.Unlock()

	if err := m.send(frame); err != nil {
		m.logger.Error("Failed to send reply for reqId " + reqID + ": " + err.Error())
		m.mu.Lock()
		item.ResultCh <- types.WsFrame{}
		if ack, ok := m.pendingAcks[reqID]; ok && ack.Seq == seq {
			ack.Timer.Stop()
			delete(m.pendingAcks, reqID)
		}
		if q, ok := m.replyQueues[reqID]; ok && len(q) > 0 {
			m.replyQueues[reqID] = q[1:]
		}
		m.mu.Unlock()
		go m.processReplyQueue(reqID)
		return
	}

	m.logger.Debug("Reply message sent via WebSocket, reqId: " + reqID)

	go func() {
		<-timer.C
		m.mu.Lock()
		ack, exists := m.pendingAcks[reqID]
		if !exists || ack.Seq != seq {
			m.mu.Unlock()
			return
		}
		delete(m.pendingAcks, reqID)
		if q, ok := m.replyQueues[reqID]; ok && len(q) > 0 {
			m.replyQueues[reqID] = q[1:]
		}
		m.mu.Unlock()

		ack.Reject(errors.New("reply ack timeout"))
		go m.processReplyQueue(reqID)
	}()
}

func (m *WsConnectionManager) handleReplyAck(reqID string, frame types.WsFrame) {
	m.mu.Lock()
	ack, ok := m.pendingAcks[reqID]
	if !ok {
		m.mu.Unlock()
		return
	}
	ack.Timer.Stop()
	delete(m.pendingAcks, reqID)

	if frame.Errcode != 0 {
		m.logger.Warn(fmt.Sprintf("Reply ack error: reqId=%s errcode=%d errmsg=%s", reqID, frame.Errcode, frame.Errmsg))
		if q, ok := m.replyQueues[reqID]; ok && len(q) > 0 {
			m.replyQueues[reqID] = q[1:]
		}
		ack.Reject(frame)
	} else {
		m.logger.Debug("Reply ack received for reqId: " + reqID)
		if q, ok := m.replyQueues[reqID]; ok && len(q) > 0 {
			m.replyQueues[reqID] = q[1:]
		}
		ack.Resolve(frame)
	}
	m.mu.Unlock()

	go m.processReplyQueue(reqID)
}

func (m *WsConnectionManager) clearPendingMessages(reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for reqID, ack := range m.pendingAcks {
		ack.Timer.Stop()
		ack.Reject(errors.New(reason + " reply for reqId: " + reqID + " cancelled"))
	}
	m.pendingAcks = make(map[string]*pendingAck)

	for reqID := range m.replyQueues {
		delete(m.replyQueues, reqID)
	}
	m.replyQueues = make(map[string][]replyQueueItem)
}

func (m *WsConnectionManager) Disconnect() {
	m.isManualClose = true
	m.stopHeartbeat()
	m.clearPendingMessages("Connection manually closed")

	if m.reconnectTimer != nil {
		m.reconnectTimer.Stop()
		m.reconnectTimer = nil
	}

	if m.ws != nil {
		m.ws.Close()
		m.ws = nil
	}
	m.connected = false

	m.logger.Info("WebSocket connection manually closed")
}

func (m *WsConnectionManager) HasPendingAck(reqID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.pendingAcks[reqID]
	return ok
}

func (m *WsConnectionManager) IsConnected() bool {
	return m.connected
}

func pow2(n int) int {
	result := 1
	for i := 0; i < n; i++ {
		result *= 2
	}
	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
