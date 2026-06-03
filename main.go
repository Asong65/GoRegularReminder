package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
	//PostQYWX("测试消息。")
	RegularRemind()
}

func RegularRemind() {
	fmt.Println("钉钉喝水提醒小助手 ver_0.3")
	fmt.Println("最后更新时间:2022年8月30日09:08:44")
	weekDay := time.Now().Weekday()
	if weekDay == 6 || weekDay == 7 {
		fmt.Println("周末就别加班了啊靓仔！")
		select {}
	}
	var timeArr = [...]int{9, 10, 11, 13, 14, 15, 16, 17}
	var maxNum = len(timeArr) - 1
	nowNum := -1
	fmt.Println("Now:", time.Now().Hour(), time.Now().Minute())
	nowHour := time.Now().Hour()
	if time.Now().Minute() == 59 {
		nowHour++
	}
	for num, v := range timeArr {
		if nowHour <= v {
			nowNum = num
			nowMinute := time.Now().Minute()
			if nowHour == v && ((nowHour < 13 && nowMinute > 0) || (nowHour >= 13 && nowMinute > 30)) {
				nowNum++
			}
			break
		}
	}
	if nowNum == -1 {
		return
	}
	if nowNum > maxNum {
		return
	}
	_time := timeArr[nowNum]
	c := cron.New(cron.WithSeconds())
	var (
		minute string
		hour   string
	)
	if _time < 12 {
		minute = "0"
	} else {
		minute = "30"
	}
	hour = strconv.Itoa(_time)
	// spec := "*/1 53 14 * * 1-5" //每周1-5 14:53开始 每隔1秒运行一次
	fmt.Println("Next:", hour, minute)
	c.AddFunc("00 * * * * ?", func() {
		now := time.Now()
		fmt.Println("现在时间：", now.Hour(), ":", now.Minute())
		text := ""
		if strconv.Itoa(now.Minute()) == minute &&
			strconv.Itoa(now.Hour()) == hour {
			//text := "测试消息。"
			//atAll := "true"
			//PostDingDing(text, atAll)
			text = "喝水提醒小助手提醒您，该喝今天的第" + strconv.Itoa(nowNum+1) + "杯水了。"
			PostQYWX(text)
			fmt.Println("已发送")
			nowNum++
			if nowNum > maxNum {
				c.Stop()
				return
			}
			_time = timeArr[nowNum]
			hour = strconv.Itoa(_time)
			if _time < 12 {
				minute = "0"
			} else {
				minute = "30"
			}
			fmt.Println("Next:", hour, minute)
		}
	})
	c.Start()
	select {}
}

// JsonType is the content type for JSON requests.
var JsonType = "application/json;charset=utf-8"

// getDingDingURL reads the DingDing webhook URL from the DINGTALK_WEBHOOK_URL
// environment variable.
func getDingDingURL() string {
	u := os.Getenv("DINGTALK_WEBHOOK_URL")
	if u == "" {
		log.Fatal("DINGTALK_WEBHOOK_URL environment variable is not set")
	}
	return u
}

// getQYWXURL reads the WeChat Work webhook URL from the QYWX_WEBHOOK_URL
// environment variable.
func getQYWXURL() string {
	u := os.Getenv("QYWX_WEBHOOK_URL")
	if u == "" {
		log.Fatal("QYWX_WEBHOOK_URL environment variable is not set")
	}
	return u
}

// PostDingDing sends a text message to DingDing.
func PostDingDing(text string, atAll string) {
	fmt.Println()
	fmt.Println(text)

	isAtAll := atAll == "true"
	payload := map[string]interface{}{
		"msgtype": "text",
		"text": map[string]string{
			"content": text,
		},
		"at": map[string]interface{}{
			"isAtAll": isAtAll,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling DingDing payload: %v", err)
		return
	}

	res, err := http.Post(getDingDingURL(), JsonType, bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error posting to DingDing: %v", err)
		return
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		log.Printf("Error reading DingDing response: %v", err)
		return
	}
	fmt.Println("接口返回值：", string(content))
}

// PostQYWX sends a text message to WeChat Work (企业微信).
func PostQYWX(text string) {
	fmt.Println()
	fmt.Println(text)

	payload := map[string]interface{}{
		"msgtype": "text",
		"text": map[string]string{
			"content": text,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling QYWX payload: %v", err)
		return
	}

	res, err := http.Post(getQYWXURL(), JsonType, bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error posting to QYWX: %v", err)
		return
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		log.Printf("Error reading QYWX response: %v", err)
		return
	}
	fmt.Println("接口返回值：", string(content))
}
