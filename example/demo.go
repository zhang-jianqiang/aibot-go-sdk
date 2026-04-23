package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/zhang-jianqiang/aibot-go-sdk/aibot"
	"github.com/zhang-jianqiang/aibot-go-sdk/types"
)

func main() {
	// Create logger
	logger := aibot.DefaultLogger

	// Create client options
	options := &aibot.WSClientOptions{
		BotID:                "aibPmItuaATxGhfjwKXb-H14mjDE6CoOVJU",
		Secret:               "lJ8twJQA9tNSw46Nykt36cMf2hxlpTKrYQQJTMXKGNp",
		WSUrl:                "wss://openws.work.weixin.qq.com",
		Logger:               logger,
		MaxReconnectAttempts: -1,
	}

	// Create client
	client := aibot.NewWSClient(options)

	// Set event handlers
	client.On("connected", func(frame types.WsFrame) {
		fmt.Println("[Connected]")
	})

	client.On("authenticated", func(frame types.WsFrame) {
		fmt.Println("[Authenticated]")
	})

	client.On("disconnected", func(frame types.WsFrame) {
		fmt.Println("[Disconnected]")
	})

	client.On("reconnecting", func(frame types.WsFrame) {
		fmt.Println("[Reconnecting...]")
	})

	client.On("error", func(frame types.WsFrame) {
		fmt.Println("[Error]")
	})

	// Message handlers
	client.On("message.text", func(frame types.WsFrame) {
		fmt.Printf("[Text Message] %s\n", string(frame.Body))
		var body map[string]any
		json.Unmarshal(frame.Body, &body)
		text := body["text"].(map[string]any)["content"].(string)
		log.Printf("收到文本: %s", text)

		streamID := aibot.GenerateReqID("stream")

		// 发送流式中间内容
		client.ReplyStream(frame.Headers, streamID, "正在思考中...", false, nil, nil)

		// 发送最终结果
		go func() {
			// 模拟处理延迟
			client.ReplyStream(frame.Headers, streamID, "你好！你说的是: \""+text+"\"", true, nil, nil)
		}()
	})

	client.On("message.image", func(frame types.WsFrame) {
		fmt.Println("[Image Message]")
	})

	client.On("event.enter_chat", func(frame types.WsFrame) {
		fmt.Println("[User Enter Chat Event]")
	})

	client.On("event.template_card_event", func(frame types.WsFrame) {
		fmt.Printf("[Template Card Event] %s\n", string(frame.Body))
	})

	// Connect
	client.Connect()

	// Wait for interrupt signal
	fmt.Println("Bot is running. Press Ctrl+C to stop.")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig

	fmt.Println("Shutting down...")
	client.Disconnect()
}
