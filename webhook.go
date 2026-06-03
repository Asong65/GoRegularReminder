package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const jsonContentType = "application/json;charset=utf-8"

// Webhook URLs
const (
	DingDingURL = "https://oapi.dingtalk.com/robot/send?access_token=c74ed8c3a605f20838dd6278daa43f733a6fa077166c10bb05e80d173ec32613"
	QYWXTestURL = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=3a5066fa-8218-4f2a-b0e7-e3d0eb4351bc"
)

// Message types for JSON marshaling

type textContent struct {
	Content string `json:"content"`
}

type textMessage struct {
	MsgType string      `json:"msgtype"`
	Text    textContent `json:"text"`
}

type dingDingAt struct {
	IsAtAll bool `json:"isAtAll"`
}

type dingDingMessage struct {
	MsgType string      `json:"msgtype"`
	Text    textContent `json:"text"`
	At      dingDingAt  `json:"at"`
}

// postWebhook sends a JSON payload to the given webhook URL and prints the response.
func postWebhook(url string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	res, err := http.Post(url, jsonContentType, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("post request: %w", err)
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	fmt.Println("接口返回值：", string(content))
	return nil
}

// PostDingDing sends a text message to a DingDing webhook.
func PostDingDing(text string, atAll bool) {
	fmt.Println()
	fmt.Println(text)

	msg := dingDingMessage{
		MsgType: "text",
		Text:    textContent{Content: text},
		At:      dingDingAt{IsAtAll: atAll},
	}

	if err := postWebhook(DingDingURL, msg); err != nil {
		fmt.Println("Error!", err)
	}
}

// PostQYWX sends a text message to a WeCom (企业微信) webhook.
func PostQYWX(text string) {
	fmt.Println()
	fmt.Println(text)

	msg := textMessage{
		MsgType: "text",
		Text:    textContent{Content: text},
	}

	if err := postWebhook(QYWXTestURL, msg); err != nil {
		fmt.Println("Error!", err)
	}
}
