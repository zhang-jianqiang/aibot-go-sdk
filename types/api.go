package types

import "encoding/json"

// ========== WebSocket Frame ==========

type WsFrameHeaders struct {
	ReqID string `json:"req_id"`
}

type WsFrame struct {
	Cmd     string          `json:"cmd,omitempty"`
	Headers WsFrameHeaders  `json:"headers"`
	Body    json.RawMessage `json:"body,omitempty"`
	Errcode int             `json:"errcode,omitempty"`
	Errmsg  string          `json:"errmsg,omitempty"`
}

// ========== Reply Sub-Structures ==========

type ReplyMsgItem struct {
	Msgtype string `json:"msgtype"`
	Image   struct {
		Base64 string `json:"base64"`
		MD5    string `json:"md5"`
	} `json:"image"`
}

type ReplyFeedback struct {
	ID string `json:"id"`
}

// ========== Stream Reply ==========

type StreamReplyBody struct {
	Msgtype string `json:"msgtype"`
	Stream  struct {
		ID       string         `json:"id"`
		Finish   bool           `json:"finish,omitempty"`
		Content  string         `json:"content,omitempty"`
		MsgItem  []ReplyMsgItem `json:"msg_item,omitempty"`
		Feedback *ReplyFeedback `json:"feedback,omitempty"`
	} `json:"stream"`
}

// ========== Welcome Reply ==========

type WelcomeTextReplyBody struct {
	Msgtype string `json:"msgtype"`
	Text    struct {
		Content string `json:"content"`
	} `json:"text"`
}

type WelcomeTemplateCardReplyBody struct {
	Msgtype      string       `json:"msgtype"`
	TemplateCard TemplateCard `json:"template_card"`
}

// ========== Template Card Reply ==========

type TemplateCardReplyBody struct {
	Msgtype      string       `json:"msgtype"`
	TemplateCard TemplateCard `json:"template_card"`
}

type StreamWithTemplateCardReplyBody struct {
	Msgtype      string       `json:"msgtype"`
	Stream       any          `json:"stream"`
	TemplateCard *TemplateCard `json:"template_card,omitempty"`
}

type UpdateTemplateCardBody struct {
	ResponseType string       `json:"response_type"`
	UserIDs      []string     `json:"userids,omitempty"`
	TemplateCard TemplateCard `json:"template_card"`
}

// ========== Template Card Structure ==========

type TemplateCardSource struct {
	IconURL   string `json:"icon_url,omitempty"`
	Desc      string `json:"desc,omitempty"`
	DescColor int    `json:"desc_color,omitempty"`
}

type TemplateCardActionMenu struct {
	Desc       string `json:"desc"`
	ActionList []struct {
		Text string `json:"text"`
		Key  string `json:"key"`
	} `json:"action_list"`
}

type TemplateCardMainTitle struct {
	Title string `json:"title,omitempty"`
	Desc  string `json:"desc,omitempty"`
}

type TemplateCardEmphasisContent struct {
	Title string `json:"title,omitempty"`
	Desc  string `json:"desc,omitempty"`
}

type TemplateCardQuoteArea struct {
	Type     int    `json:"type,omitempty"`
	URL      string `json:"url,omitempty"`
	AppID    string `json:"appid,omitempty"`
	PagePath string `json:"pagepath,omitempty"`
	Title    string `json:"title,omitempty"`
	QuoteText string `json:"quote_text,omitempty"`
}

type TemplateCardHorizontalContent struct {
	Type    int    `json:"type,omitempty"`
	KeyName string `json:"keyname"`
	Value   string `json:"value,omitempty"`
	URL     string `json:"url,omitempty"`
	UserID  string `json:"userid,omitempty"`
}

type TemplateCardJumpAction struct {
	Type     int    `json:"type,omitempty"`
	Title    string `json:"title"`
	URL      string `json:"url,omitempty"`
	AppID    string `json:"appid,omitempty"`
	PagePath string `json:"pagepath,omitempty"`
	Question string `json:"question,omitempty"`
}

type TemplateCardAction struct {
	Type     int    `json:"type"`
	URL      string `json:"url,omitempty"`
	AppID    string `json:"appid,omitempty"`
	PagePath string `json:"pagepath,omitempty"`
}

type TemplateCardVerticalContent struct {
	Title string `json:"title"`
	Desc  string `json:"desc,omitempty"`
}

type TemplateCardImage struct {
	URL         string  `json:"url"`
	AspectRatio float64 `json:"aspect_ratio,omitempty"`
}

type TemplateCardImageTextArea struct {
	Type     int    `json:"type,omitempty"`
	URL      string `json:"url,omitempty"`
	AppID    string `json:"appid,omitempty"`
	PagePath string `json:"pagepath,omitempty"`
	Title    string `json:"title,omitempty"`
	Desc     string `json:"desc,omitempty"`
	ImageURL string `json:"image_url"`
}

type TemplateCardSubmitButton struct {
	Text string `json:"text"`
	Key  string `json:"key"`
}

type TemplateCardSelectionItem struct {
	QuestionKey string `json:"question_key"`
	Title       string `json:"title,omitempty"`
	Disable     bool   `json:"disable,omitempty"`
	SelectedID  string `json:"selected_id,omitempty"`
	OptionList  []struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	} `json:"option_list"`
}

type TemplateCardButton struct {
	Text  string `json:"text"`
	Style int    `json:"style,omitempty"`
	Key   string `json:"key"`
}

type TemplateCardCheckbox struct {
	QuestionKey string `json:"question_key"`
	Disable     bool   `json:"disable,omitempty"`
	Mode        int    `json:"mode,omitempty"`
	OptionList  []struct {
		ID       string `json:"id"`
		Text     string `json:"text"`
		IsChecked bool   `json:"is_checked,omitempty"`
	} `json:"option_list"`
}

type TemplateCard struct {
	CardType         string                       `json:"card_type"`
	Source           *TemplateCardSource          `json:"source,omitempty"`
	ActionMenu       *TemplateCardActionMenu      `json:"action_menu,omitempty"`
	MainTitle        *TemplateCardMainTitle       `json:"main_title,omitempty"`
	EmphasisContent  *TemplateCardEmphasisContent `json:"emphasis_content,omitempty"`
	QuoteArea        *TemplateCardQuoteArea       `json:"quote_area,omitempty"`
	SubTitleText     string                       `json:"sub_title_text,omitempty"`
	HorizontalContentList []TemplateCardHorizontalContent `json:"horizontal_content_list,omitempty"`
	JumpList         []TemplateCardJumpAction     `json:"jump_list,omitempty"`
	CardAction       *TemplateCardAction          `json:"card_action,omitempty"`
	CardImage        *TemplateCardImage           `json:"card_image,omitempty"`
	ImageTextArea    *TemplateCardImageTextArea   `json:"image_text_area,omitempty"`
	VerticalContentList []TemplateCardVerticalContent `json:"vertical_content_list,omitempty"`
	ButtonSelection  *TemplateCardSelectionItem   `json:"button_selection,omitempty"`
	ButtonList       []TemplateCardButton         `json:"button_list,omitempty"`
	Checkbox         *TemplateCardCheckbox        `json:"checkbox,omitempty"`
	SelectList       []TemplateCardSelectionItem  `json:"select_list,omitempty"`
	SubmitButton     *TemplateCardSubmitButton    `json:"submit_button,omitempty"`
	TaskID           string                       `json:"task_id,omitempty"`
	Feedback         *ReplyFeedback               `json:"feedback,omitempty"`
}

// ========== Send Message ==========

type SendMarkdownMsgBody struct {
	Msgtype  string `json:"msgtype"`
	Markdown struct {
		Content string `json:"content"`
	} `json:"markdown"`
}

type SendTemplateCardMsgBody struct {
	Msgtype      string       `json:"msgtype"`
	TemplateCard TemplateCard `json:"template_card"`
}

type SendMediaMsgBody struct {
	Msgtype string `json:"msgtype"`
	File    *struct {
		MediaID string `json:"media_id"`
	} `json:"file,omitempty"`
	Image *struct {
		MediaID string `json:"media_id"`
	} `json:"image,omitempty"`
	Voice *struct {
		MediaID string `json:"media_id"`
	} `json:"voice,omitempty"`
	Video *struct {
		MediaID     string `json:"media_id"`
		Title       string `json:"title,omitempty"`
		Description string `json:"description,omitempty"`
	} `json:"video,omitempty"`
}

// ========== Upload Media ==========

type UploadMediaOptions struct {
	Type     WeComMediaType `json:"type"`
	Filename string         `json:"filename"`
}

type UploadMediaInitBody struct {
	Type        WeComMediaType `json:"type"`
	Filename    string         `json:"filename"`
	TotalSize   int            `json:"total_size"`
	TotalChunks int            `json:"total_chunks"`
	MD5         string         `json:"md5,omitempty"`
}

type UploadMediaInitResult struct {
	UploadID string `json:"upload_id"`
}

type UploadMediaChunkBody struct {
	UploadID    string `json:"upload_id"`
	ChunkIndex  int    `json:"chunk_index"`
	Base64Data  string `json:"base64_data"`
}

type UploadMediaFinishBody struct {
	UploadID string `json:"upload_id"`
}

type UploadMediaFinishResult struct {
	Type      WeComMediaType `json:"type"`
	MediaID   string         `json:"media_id"`
	CreatedAt string         `json:"created_at"`
}
