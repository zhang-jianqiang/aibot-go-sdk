# aibot-go-sdk

企业微信智能机器人 Go SDK —— 基于 WebSocket 长连接通道，提供消息收发、流式回复、模板卡片、事件回调、文件下载解密、媒体素材上传等核心能力。

## ✨ 特性

- 🔗 **WebSocket 长连接** — 基于 `wss://openws.work.weixin.qq.com` 内置默认地址，开箱即用【注：私有部署企业需要在企业管理端查看该长连接地址】
- 🔐 **自动认证** — 连接建立后自动发送认证帧（botId + secret）
- 💓 **心跳保活** — 自动维护心跳，连续未收到 ack 时自动判定连接异常
- 🔄 **断线重连** — 指数退避重连策略（1s → 2s → 4s → ... → 30s 上限），支持自定义最大重连次数
- 📨 **消息分发** — 自动解析消息类型并触发对应事件（text / image / mixed / voice / file）
- 🌊 **流式回复** — 内置流式回复方法，支持 Markdown 和图文混排
- 🃏 **模板卡片** — 支持回复模板卡片消息、流式+卡片组合回复、更新卡片
- 📤 **主动推送** — 支持向指定会话主动发送 Markdown、模板卡片或媒体消息，无需依赖回调帧
- 📡 **事件回调** — 支持进入会话、模板卡片按钮点击、用户反馈等事件
- ⏩ **串行回复队列** — 同一 req_id 的回复消息串行发送，自动等待回执
- 🔒 **文件下载解密** — 内置 AES-256-CBC 文件解密，每个图片/文件消息自带独立的 aeskey
- 📎 **媒体素材上传** — 支持分片上传临时素材（file/image/voice/video），自动管理并发与重试
- 🪵 **可插拔日志** — 支持自定义 Logger，内置带时间戳的 DefaultLogger

## 📦 安装

```bash
go get github.com/zhang-jianqiang/aibot-go-sdk
```

## 🚀 快速开始

```go
package main

import (
	"encoding/json"
	"log"

	"github.com/zhang-jianqiang/aibot-go-sdk/aibot"
	"github.com/zhang-jianqiang/aibot-go-sdk/types"
)

func main() {
	// 1. 创建客户端实例
	wsClient := aibot.NewWSClient(&types.WSClientOptions{
		BotID:  "your-bot-id",       // 企业微信后台获取的机器人 ID
		Secret: "your-bot-secret",  // 企业微信后台获取的机器人 Secret
	})

	// 2. 建立连接
	wsClient.Connect()

	// 3. 监听认证成功
	wsClient.On("authenticated", func(frame types.WsFrame) {
		log.Println("🔐 认证成功")
	})

	// 4. 监听文本消息并进行流式回复
	wsClient.On("message.text", func(frame types.WsFrame) {
		var body map[string]any
		json.Unmarshal(frame.Body, &body)
		text := body["text"].(map[string]any)["content"].(string)
		log.Printf("收到文本: %s", text)

		streamID := aibot.GenerateReqID("stream")

		// 发送流式中间内容
		wsClient.ReplyStream(frame.Headers, streamID, "正在思考中...", false, nil, nil)

		// 发送最终结果
		go func() {
			// 模拟处理延迟
			wsClient.ReplyStream(frame.Headers, streamID, "你好！你说的是: \""+text+"\"", true, nil, nil)
		}()
	})

	// 5. 监听进入会话事件（发送欢迎语）
	wsClient.On("event.enter_chat", func(frame types.WsFrame) {
		wsClient.ReplyWelcome(frame.Headers, map[string]any{
			"msgtype": "text",
			"text":    map[string]any{"content": "您好！我是智能助手，有什么可以帮您的吗？"},
		})
	})

	// 6. 优雅退出
	// select {} // 阻塞主进程
}
```

---

## 📖 API 文档

### `WSClient`

核心客户端类，提供连接管理、消息收发等功能。

#### 构造函数

```go
wsClient := aibot.NewWSClient(options *types.WSClientOptions)
```

#### 方法一览

| 方法                                                                  | 说明                                                   | 返回值                              |
| --------------------------------------------------------------------- | ------------------------------------------------------ | ----------------------------------- |
| `Connect()`                                                           | 建立 WebSocket 连接，连接后自动认证                    | `*WSClient`（支持链式调用）          |
| `Disconnect()`                                                        | 主动断开连接                                           | `void`                              |
| `ReplyStream(frame, streamId, content, finish, msgItem, feedback)`  | 发送流式文本回复（支持 Markdown）                       | `types.WsFrame`                     |
| `ReplyWelcome(frame, body)`                                           | 发送欢迎语回复（文本或模板卡片），需 5s 内调用          | `types.WsFrame`                     |
| `ReplyTemplateCard(frame, templateCard, feedback?)`                  | 回复模板卡片消息                                        | `types.WsFrame`                     |
| `ReplyStreamWithCard(frame, streamId, content, finish, options?)`     | 流式消息 + 模板卡片组合回复                            | `types.WsFrame`                     |
| `UpdateTemplateCard(frame, templateCard, userids?)`                  | 更新模板卡片（响应 template_card_event），需 5s 内调用 | `types.WsFrame`                     |
| `SendMessage(chatid, body)`                                          | 主动发送消息（Markdown / 模板卡片 / 媒体），无需回调帧 | `types.WsFrame`                     |
| `UploadMedia(fileData, options)`                                     | 上传临时素材（三步分片上传），返回 `media_id`          | `(types.UploadMediaFinishResult, error)` |
| `ReplyMedia(frame, mediaType, mediaId, videoOptions?)`               | 被动回复媒体消息（file/image/voice/video）              | `types.WsFrame`                     |
| `SendMediaMessage(chatid, mediaType, mediaId, videoOptions?)`         | 主动发送媒体消息                                        | `types.WsFrame`                     |
| `DownloadFile(url, aesKey)`                                          | 下载文件并 AES 解密，返回文件数据及文件名               | `([]byte, string, error)`           |

#### 属性

| 属性           | 说明                            | 类型              |
| -------------- | ------------------------------- | ----------------- |
| `IsConnected()` | 当前 WebSocket 连接状态（方法）  | `bool`            |
| `API()`         | 内部 API 客户端实例（高级用途）  | `*apiclient.WeComApiClient` |

---

### `ReplyStream` 详细说明

发送流式文本回复（便捷方法，支持 Markdown）。

```go
wsClient.ReplyStream(
    frame types.WsFrameHeaders, // 收到的原始 WebSocket 帧（透传 req_id）
    streamID string,           // 流式消息 ID（使用 aibot.GenerateReqID("stream") 生成）
    content string,            // 回复内容（支持 Markdown），最长 20480 字节
    finish bool,               // 是否结束流式消息，默认 false
    msgItem []types.ReplyMsgItem, // 图文混排项（仅 finish=true 时有效，最多 10 个）
    feedback *types.ReplyFeedback, // 反馈信息（仅首次回复时设置）
) types.WsFrame
```

使用示例：

```go
streamID := aibot.GenerateReqID("stream")

// 发送流式中间内容
wsClient.ReplyStream(frame.Headers, streamID, "正在处理中...", false, nil, nil)

// 发送最终结果（finish=true 表示结束流）
wsClient.ReplyStream(frame.Headers, streamID, "处理完成！结果是...", true, nil, nil)
```

---

### `ReplyWelcome` 详细说明

发送欢迎语回复，需在收到 `event.enter_chat` 事件 **5 秒内**调用，超时将无法发送。

```go
// 文本欢迎语
wsClient.ReplyWelcome(frame.Headers, map[string]any{
    "msgtype": "text",
    "text":    map[string]any{"content": "欢迎！"},
})

// 模板卡片欢迎语
wsClient.ReplyWelcome(frame.Headers, map[string]any{
    "msgtype":      "template_card",
    "template_card": types.TemplateCard{
        CardType:  "text_notice",
        MainTitle: &types.TemplateCardMainTitle{Title: "欢迎"},
    },
})
```

---

### `ReplyTemplateCard` 详细说明

回复模板卡片消息。收到消息回调或进入会话事件后使用。

```go
wsClient.ReplyTemplateCard(
    frame types.WsFrameHeaders,   // 收到的原始 WebSocket 帧
    templateCard types.TemplateCard, // 模板卡片内容
    feedback *types.ReplyFeedback,    // 反馈信息（可选）
) types.WsFrame
```

---

### `ReplyStreamWithCard` 详细说明

发送流式消息 + 模板卡片组合回复。首次回复时必须返回 stream 的 id；`template_card` 同一消息只能回复一次。

```go
wsClient.ReplyStreamWithCard(
    frame types.WsFrameHeaders, // 收到的原始 WebSocket 帧
    streamID string,            // 流式消息 ID
    content string,             // 回复内容（支持 Markdown）
    finish bool,                // 是否结束流式消息，默认 false
    options *aibot.StreamWithCardOptions, // 可选参数
) types.WsFrame
```

使用示例：

```go
streamID := aibot.GenerateReqID("stream")

// 首次回复：带卡片
wsClient.ReplyStreamWithCard(frame.Headers, streamID, "正在处理...", false, &aibot.StreamWithCardOptions{
    TemplateCard: &types.TemplateCard{
        CardType:   "button_interaction",
        MainTitle:  &types.TemplateCardMainTitle{Title: "操作面板"},
        ButtonList: []types.TemplateCardButton{{Text: "确认", Key: "confirm"}},
        TaskID:     fmt.Sprintf("task_%d", time.Now().UnixMilli()),
    },
})

// 流式结束
wsClient.ReplyStreamWithCard(frame.Headers, streamID, "处理完成！", true, nil)
```

---

### `UpdateTemplateCard` 详细说明

更新模板卡片，需在收到 `event.template_card_event` 事件 **5 秒内**调用。

```go
wsClient.UpdateTemplateCard(
    frame types.WsFrameHeaders,  // 对应事件的 WebSocket 帧（需包含该事件的 req_id）
    templateCard types.TemplateCard, // 模板卡片内容（task_id 需与回调收到的 task_id 一致）
    userids []string,            // 要替换模版卡片消息的 userid 列表，不填则替换所有用户
) types.WsFrame
```

---

### `SendMessage` 详细说明

主动向指定会话推送消息，无需依赖收到的回调帧。

```go
wsClient.SendMessage(
    chatid string, // 会话 ID，单聊填用户的 userid，群聊填对应群聊的 chatid
    body any,      // 消息体（map[string]any，支持 markdown / template_card 格式）
) types.WsFrame
```

使用示例：

```go
// 发送 Markdown 消息
wsClient.SendMessage("userid_or_chatid", map[string]any{
    "msgtype": "markdown",
    "markdown": map[string]any{"content": "这是一条**主动推送**的消息"},
})

// 发送模板卡片消息
wsClient.SendMessage("userid_or_chatid", map[string]any{
    "msgtype":      "template_card",
    "template_card": types.TemplateCard{
        CardType:  "text_notice",
        MainTitle: &types.TemplateCardMainTitle{Title: "通知"},
    },
})
```

---

### `UploadMedia` 详细说明

通过 WebSocket 长连接执行三步分片上传：`init → chunk × N → finish`。

- 单个分片不超过 **512KB**（Base64 编码前），最多 **100 个**分片（约 50MB 上限）
- 自动根据分片数调整并发数（1\~4 分片全并发；5\~10 分片并发 3；>10 分片并发 2）
- 单分片上传失败自动重试（最多 2 次）

```go
wsClient.UploadMedia(
    fileData []byte,                // 文件数据
    options types.UploadMediaOptions, // { Type: types.WeComMediaType, Filename: string }
) (types.UploadMediaFinishResult, error) // { Type, MediaID, CreatedAt }
```

使用示例：

```go
// 上传图片
imageData, err := os.ReadFile("/path/to/image.png")
if err != nil {
    log.Fatal(err)
}
result, err := wsClient.UploadMedia(imageData, types.UploadMediaOptions{
    Type:     types.WeComMediaTypeImage,
    Filename: "image.png",
})
if err != nil {
    log.Fatalf("上传失败: %v", err)
}
log.Printf("上传成功，media_id: %s", result.MediaID)

// 使用 media_id 回复图片消息
wsClient.ReplyMedia(frame.Headers, types.WeComMediaTypeImage, result.MediaID, nil)
```

---

### `ReplyMedia` 详细说明

被动回复媒体消息（通过 `aibot_respond_msg` 通道）。

```go
wsClient.ReplyMedia(
    frame types.WsFrameHeaders,  // 收到的原始 WebSocket 帧
    mediaType types.WeComMediaType, // 媒体类型：'file' | 'image' | 'voice' | 'video'
    mediaID string,              // 临时素材 media_id（通过 UploadMedia 获取）
    videoOptions *aibot.VideoOptions, // 视频消息可选参数（仅 mediaType='video' 时生效）
) types.WsFrame
```

---

### `SendMediaMessage` 详细说明

主动发送媒体消息（通过 `aibot_send_msg` 通道推送）。

```go
wsClient.SendMediaMessage(
    chatid string,               // 会话 ID
    mediaType types.WeComMediaType, // 媒体类型
    mediaID string,               // 临时素材 media_id
    videoOptions *aibot.VideoOptions, // 视频消息可选参数
) types.WsFrame
```

---

### `DownloadFile` 使用示例

```go
// aesKey 取自消息体中的 image.aeskey 或 file.aeskey
wsClient.On("message.image", func(frame types.WsFrame) {
    var body map[string]any
    json.Unmarshal(frame.Body, &body)
    imageData := body["image"].(map[string]any)
    imageURL := imageData["url"].(string)
    aesKey := imageData["aeskey"].(string)

    data, filename, err := wsClient.DownloadFile(imageURL, aesKey)
    if err != nil {
        log.Printf("下载失败: %v", err)
        return
    }
    log.Printf("文件名: %s, 大小: %d bytes", filename, len(data))
})
```

---

## ⚙️ 配置选项

`WSClientOptions` 完整配置：

| 参数                     | 类型      | 必填 | 默认值                              | 说明                                           |
| ------------------------ | --------- | ---- | ---------------------------------- | ---------------------------------------------- |
| `BotID`                  | `string`  | ✅   | —                                  | 机器人 ID（企业微信后台获取）                  |
| `Secret`                 | `string`  | ✅   | —                                  | 机器人 Secret（企业微信后台获取）              |
| `ReconnectInterval`      | `int`     | —    | `1000`                             | 重连基础延迟（毫秒），实际延迟按指数退避递增     |
| `MaxReconnectAttempts`  | `int`     | —    | `10`                               | 最大重连次数（`-1` 表示无限重连）                |
| `MaxAuthFailureAttempts` | `int`     | —    | `5`                                | 认证失败时的最大重试次数（`-1` 表示无限重试）     |
| `HeartbeatInterval`      | `int`     | —    | `30000`                            | 心跳间隔（毫秒）                               |
| `RequestTimeout`         | `int`     | —    | `10000`                            | HTTP 请求超时时间（毫秒）                       |
| `WSUrl`                  | `string`  | —    | `wss://openws.work.weixin.qq.com`  | 自定义 WebSocket 连接地址                      |
| `WSOptions`              | `any`     | —    | —                                  | 传递给底层 WebSocket 的连接选项（如 TLS 配置）  |
| `MaxReplyQueueSize`      | `int`     | —    | `500`                              | 单个 req_id 的回复队列最大长度                  |
| `Logger`                 | `Logger`  | —    | `DefaultLogger`                    | 自定义日志实例                                 |

---

## 📡 事件列表

所有事件均通过 `wsClient.On(event, handler)` 监听：

| 事件                        | 回调参数                        | 说明                                         |
| --------------------------- | ------------------------------- | -------------------------------------------- |
| `connected`                 | `WsFrame`（空帧）               | WebSocket 连接建立                           |
| `authenticated`             | `WsFrame`（空帧）               | 认证成功                                     |
| `disconnected`              | `WsFrame`（含 reason）         | 连接断开                                     |
| `reconnecting`              | `WsFrame`（含 attempt）        | 正在重连（第 N 次）                          |
| `error`                     | `WsFrame`（含 err）            | 发生错误                                     |
| `message`                   | `WsFrame<BaseMessage>`         | 收到消息（所有类型）                         |
| `message.text`              | `WsFrame<TextMessage>`          | 收到文本消息                                 |
| `message.image`             | `WsFrame<ImageMessage>`         | 收到图片消息                                 |
| `message.mixed`             | `WsFrame<MixedMessage>`         | 收到图文混排消息                             |
| `message.voice`             | `WsFrame<VoiceMessage>`         | 收到语音消息                                 |
| `message.file`              | `WsFrame<FileMessage>`          | 收到文件消息                                 |
| `message.video`             | `WsFrame<VideoMessage>`         | 收到视频消息                                 |
| `event`                     | `WsFrame<EventMessage>`         | 收到事件回调（所有事件类型）                 |
| `event.enter_chat`          | `WsFrame<EventMessage>`         | 收到进入会话事件（用户当天首次进入单聊会话） |
| `event.template_card_event` | `WsFrame<EventMessage>`        | 收到模板卡片事件（用户点击卡片按钮）         |
| `event.feedback_event`      | `WsFrame<EventMessage>`        | 收到用户反馈事件                             |

---

## 📋 消息类型

SDK 支持以下消息类型（`MessageType` 常量）：

| 类型   | 值         | 说明                                                     |
| ------ | ---------- | -------------------------------------------------------- |
| `Text`  | `'text'`  | 文本消息                                                 |
| `Image` | `'image'` | 图片消息（URL 已加密，使用消息中的 `image.aeskey` 解密） |
| `Mixed` | `'mixed'` | 图文混排消息（包含 text / image 子项）                   |
| `Voice` | `'voice'` | 语音消息（已转文本）                                     |
| `File`  | `'file'`  | 文件消息（URL 已加密，使用消息中的 `file.aeskey` 解密）   |
| `Video` | `'video'` | 视频消息（URL 已加密，使用消息中的 `video.aeskey` 解密） |

SDK 支持以下事件类型（`EventType` 常量）：

| 类型                  | 值                        | 说明                                         |
| --------------------- | ------------------------- | -------------------------------------------- |
| `EnterChat`           | `'enter_chat'`           | 进入会话事件：用户当天首次进入机器人单聊会话 |
| `TemplateCardEvent`   | `'template_card_event'` | 模板卡片事件：用户点击模板卡片按钮         |
| `FeedbackEvent`        | `'feedback_event'`       | 用户反馈事件：用户对机器人回复进行反馈      |

SDK 支持以下媒体类型（`WeComMediaType` 常量）：

| 类型    | 值        | 说明 |
| ------- | --------- | ---- |
| —       | `'file'`  | 文件 |
| —       | `'image'` | 图片 |
| —       | `'voice'` | 语音 |
| —       | `'video'` | 视频 |

---

## 🃏 模板卡片类型

SDK 支持以下模板卡片类型（`TemplateCardType` 常量）：

| 类型                    | 值                        | 说明               |
| ----------------------- | ------------------------- | ------------------ |
| `TextNotice`            | `'text_notice'`           | 文本通知模版卡片   |
| `NewsNotice`            | `'news_notice'`           | 图文展示模版卡片   |
| `ButtonInteraction`     | `'button_interaction'`    | 按钮交互模版卡片   |
| `VoteInteraction`       | `'vote_interaction'`      | 投票选择模版卡片   |
| `MultipleInteraction`   | `'multiple_interaction'`  | 多项选择模版卡片   |

---

## 🔀 消息帧结构

### `WsFrame`

```go
type WsFrame struct {
	Cmd     string          `json:"cmd,omitempty"`     // 命令类型
	Headers WsFrameHeaders   `json:"headers"`           // 请求头信息
	Body    json.RawMessage `json:"body,omitempty"`    // 消息体
	Errcode int              `json:"errcode,omitempty"`   // 响应错误码
	Errmsg  string          `json:"errmsg,omitempty"`    // 响应错误信息
}

type WsFrameHeaders struct {
	ReqID string `json:"req_id"` // 请求 ID（回复时需透传）
}
```

### `BaseMessage`（消息体基础结构）

```go
type BaseMessage struct {
	Msgid       string         `json:"msgid"`        // 消息唯一标识
	Aibotid     string         `json:"aibotid"`      // 机器人 ID
	Chatid      string         `json:"chatid,omitempty"`  // 群聊 ID（群聊时返回）
	ChatType    string         `json:"chattype"`     // 会话类型：single / group
	From        MessageFrom    `json:"from"`         // 发送者信息
	CreateTime  int64          `json:"create_time,omitempty"`  // 事件产生的时间戳
	ResponseURL string         `json:"response_url,omitempty"` // 支持主动回复消息的临时 url
	Msgtype     string         `json:"msgtype"`       // 消息类型
	Quote       *QuoteContent  `json:"quote,omitempty"` // 引用消息内容
}
```

---

## 🪵 自定义日志

实现 `Logger` 接口即可自定义日志输出：

```go
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}
```

使用示例：

```go
wsClient := aibot.NewWSClient(&types.WSClientOptions{
	BotID:  "your-bot-id",
	Secret: "your-bot-secret",
	Logger: &MyLogger{},
})
```

---

## 🔧 WebSocket 命令协议

以下为 SDK 内部使用的 WebSocket 命令常量（`WsCmd`），了解底层协议有助于高级调试：

| 方向          | 常量                  | 值                          | 说明                |
| ------------- | --------------------- | --------------------------- | ------------------- |
| 开发者 → 企微 | `WsCmdSubscribe`      | `aibot_subscribe`           | 认证订阅            |
| 开发者 → 企微 | `WsCmdHeartbeat`      | `ping`                      | 心跳                |
| 开发者 → 企微 | `WsCmdResponse`       | `aibot_respond_msg`         | 回复消息            |
| 开发者 → 企微 | `WsCmdResponseWelcome` | `aibot_respond_welcome_msg` | 回复欢迎语          |
| 开发者 → 企微 | `WsCmdResponseUpdate`  | `aibot_respond_update_msg`  | 更新模板卡片        |
| 开发者 → 企微 | `WsCmdSendMsg`        | `aibot_send_msg`            | 主动发送消息        |
| 开发者 → 企微 | `WsCmdUploadMediaInit`  | `aibot_upload_media_init`   | 上传素材 - 初始化   |
| 开发者 → 企微 | `WsCmdUploadMediaChunk` | `aibot_upload_media_chunk`  | 上传素材 - 分片     |
| 开发者 → 企微 | `WsCmdUploadMediaFinish`| `aibot_upload_media_finish` | 上传素材 - 完成     |
| 企微 → 开发者 | `WsCmdCallback`        | `aibot_msg_callback`        | 消息推送回调        |
| 企微 → 开发者 | `WsCmdEventCallback`   | `aibot_event_callback`      | 事件推送回调        |

---

## 📂 项目结构

```
aibot-go-sdk/
├── go.mod
├── README.md
├── aibot/
│   ├── client.go      # WSClient 核心客户端
│   └── export.go      # 导出（类型别名/常量/工具函数）
├── ws/
│   └── ws.go          # WebSocket 长连接管理器
├── handler/
│   └── handler.go    # 消息解析与事件分发
├── apiclient/
│   └── apiclient.go  # HTTP API 客户端（文件下载）
├── crypto/
│   └── crypto.go     # AES-256-CBC 文件解密
├── logger/
│   └── logger.go      # 日志接口
├── utils/
│   └── utils.go      # 工具方法（GenerateReqID 等）
├── types/
│   ├── constants.go  # 枚举/常量（MessageType/EventType/WsCmd 等）
│   ├── message.go    # 消息/事件结构体
│   ├── api.go        # WS帧/模板卡片/上传/发送结构体
│   ├── config.go     # WSClientOptions
│   └── common.go     # Logger接口/错误类型
└── wecomcrypto/
    └── wecomcrypto.go # 消息加解密/签名
```

---

## 🧩 完整使用示例

### 流式回复 + 图文混排

```go
package main

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/zhang-jianqiang/aibot-go-sdk/aibot"
	"github.com/zhang-jianqiang/aibot-go-sdk/types"
)

func main() {
	wsClient := aibot.NewWSClient(&types.WSClientOptions{
		BotID:  "your-bot-id",
		Secret: "your-bot-secret",
	})

	wsClient.Connect()

	wsClient.On("message.text", func(frame types.WsFrame) {
		streamID := aibot.GenerateReqID("stream")

		// 流式中间内容
		wsClient.ReplyStream(frame.Headers, streamID, "正在生成图文内容...", false, nil, nil)

		// 读取图片并准备图文混排项（仅 finish=true 时有效）
		imageData, err := os.ReadFile("/path/to/image.jpg")
		if err != nil {
			log.Printf("读取图片失败: %v", err)
			return
		}
		base64Str := base64.StdEncoding.EncodeToString(imageData)
		md5Hash := fmt.Sprintf("%x", md5.Sum(imageData))

		msgItem := []types.ReplyMsgItem{
			{
				Msgtype: "image",
				Image: struct {
					Base64 string `json:"base64"`
					MD5    string `json:"md5"`
				}{Base64: base64Str, MD5: md5Hash},
			},
		}

		// 流式结束，附带图片
		wsClient.ReplyStream(frame.Headers, streamID, "这是最终结果", true, msgItem, nil)
	})
}
```

### 上传素材 + 回复媒体消息

```go
wsClient.On("message.text", func(frame types.WsFrame) {
	fileData, err := os.ReadFile("/path/to/document.pdf")
	if err != nil {
		log.Printf("读取文件失败: %v", err)
		return
	}

	result, err := wsClient.UploadMedia(fileData, types.UploadMediaOptions{
		Type:     types.WeComMediaTypeFile,
		Filename: "document.pdf",
	})
	if err != nil {
		log.Printf("上传失败: %v", err)
		return
	}

	// 使用 media_id 被动回复文件消息
	wsClient.ReplyMedia(frame.Headers, types.WeComMediaTypeFile, result.MediaID, nil)
})
```

### 主动推送消息

```go
// 在认证成功后，可以随时主动推送消息
wsClient.On("authenticated", func(frame types.WsFrame) {
	// 向指定用户推送 Markdown 消息
	wsClient.SendMessage("target_userid", map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]any{"content": "# 通知\n\n这是一条**主动推送**的消息。"},
	})

	// 主动推送媒体消息
	imageData, _ := os.ReadFile("/path/to/photo.jpg")
	result, _ := wsClient.UploadMedia(imageData, types.UploadMediaOptions{
		Type:     types.WeComMediaTypeImage,
		Filename: "photo.jpg",
	})
	wsClient.SendMediaMessage("target_userid", types.WeComMediaTypeImage, result.MediaID, nil)
})
```

### 模板卡片交互

```go
// 回复带按钮的模板卡片
wsClient.On("message.text", func(frame types.WsFrame) {
	wsClient.ReplyTemplateCard(frame.Headers, types.TemplateCard{
		CardType: "button_interaction",
		MainTitle: &types.TemplateCardMainTitle{
			Title: "请选择操作",
			Desc:  "点击下方按钮进行操作",
		},
		ButtonList: []types.TemplateCardButton{
			{Text: "确认", Style: 1, Key: "btn_confirm"},
			{Text: "取消", Style: 2, Key: "btn_cancel"},
		},
		TaskID: fmt.Sprintf("task_%d", time.Now().UnixMilli()),
	}, nil)
})

// 监听卡片按钮点击事件并更新卡片
wsClient.On("event.template_card_event", func(frame types.WsFrame) {
	var body map[string]any
	json.Unmarshal(frame.Body, &body)

	eventData := body["event"].(map[string]any)
	eventKey := eventData["event_key"].(string)
	taskID := eventData["task_id"].(string)

	title := "已取消 ❌"
	if eventKey == "btn_confirm" {
		title = "已确认 ✅"
	}

	wsClient.UpdateTemplateCard(frame.Headers, types.TemplateCard{
		CardType:  "text_notice",
		MainTitle: &types.TemplateCardMainTitle{Title: title},
		TaskID:    taskID,
	}, nil)
})
```

### 文件下载解密

```go
// 处理图片消息
wsClient.On("message.image", func(frame types.WsFrame) {
	var body map[string]any
	json.Unmarshal(frame.Body, &body)

	imageData := body["image"].(map[string]any)
	imageURL := imageData["url"].(string)
	aesKey := imageData["aeskey"].(string)

	data, filename, err := wsClient.DownloadFile(imageURL, aesKey)
	if err != nil {
		log.Printf("下载失败: %v", err)
		return
	}

	savePath := filename
	if savePath == "" {
		savePath = fmt.Sprintf("image_%d.jpg", time.Now().UnixMilli())
	}

	os.WriteFile(savePath, data, 0644)
	log.Printf("图片已保存: %s (%d bytes)", savePath, len(data))
})

// 处理文件消息
wsClient.On("message.file", func(frame types.WsFrame) {
	var body map[string]any
	json.Unmarshal(frame.Body, &body)

	fileData := body["file"].(map[string]any)
	fileURL := fileData["url"].(string)
	aesKey := fileData["aeskey"].(string)

	data, filename, err := wsClient.DownloadFile(fileURL, aesKey)
	if err != nil {
		log.Printf("下载失败: %v", err)
		return
	}

	savePath := filename
	if savePath == "" {
		savePath = fmt.Sprintf("file_%d", time.Now().UnixMilli())
	}

	os.WriteFile(savePath, data, 0644)
	log.Printf("文件已保存: %s (%d bytes)", savePath, len(data))
})
```

---

## 🔗 导出说明

SDK 包级导出以下常量和函数：

| 类别   | 导出项                                                                 |
| ------ | --------------------------------------------------------------------- |
| **类** | `WSClient`（通过 `aibot.NewWSClient` 构造）                           |
| **函数** | `GenerateReqID`、`GenerateRandomString`、`DecryptFile`、`NewWecomCrypto` |
| **类型别名** | `MessageType`、`EventType`、`TemplateCardType`、`WsCmd`、`WeComMediaType`、`WsFrame`、`WsFrameHeaders`、`TemplateCard`、`UploadMediaOptions`、`UploadMediaFinishResult`、`Logger` 等 |

示例：

```go
import (
	"github.com/zhang-jianqiang/aibot-go-sdk/aibot"
	"github.com/zhang-jianqiang/aibot-go-sdk/types"
)

// 构造客户端
wsClient := aibot.NewWSClient(&types.WSClientOptions{...})

// 生成请求 ID
streamID := aibot.GenerateReqID("stream")

// 文件解密
decrypted, err := aibot.DecryptFile(data, aesKey)

// 加解密工具
crypto, _ := aibot.NewWecomCrypto(token, encodingAESKey, receiveID)
```

---

## 📄 License

MIT
