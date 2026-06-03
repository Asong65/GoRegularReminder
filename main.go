package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
	if err := RegularRemind(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func RegularRemind() error {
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
		return nil
	}
	if nowNum > maxNum {
		return nil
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
	fmt.Println("Next:", hour, minute)
	_, err := c.AddFunc("00 * * * * ?", func() {
		now := time.Now()
		fmt.Println("现在时间：", now.Hour(), ":", now.Minute())
		if strconv.Itoa(now.Minute()) == minute &&
			strconv.Itoa(now.Hour()) == hour {
			text := "喝水提醒小助手提醒您，该喝今天的第" + strconv.Itoa(nowNum+1) + "杯水了。"
			if err := PostQYWX(text); err != nil {
				fmt.Fprintf(os.Stderr, "PostQYWX failed: %v\n", err)
				return
			}
			fmt.Println("已发送")
			if nowNum >= maxNum {
				c.Stop()
				return
			}
			nowNum++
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
	if err != nil {
		return fmt.Errorf("failed to add cron job: %w", err)
	}
	c.Start()
	select {}
}

// JsonType is the content type for JSON requests.
var JsonType = "application/json;charset=utf-8"

// DingDingUrl is the DingTalk webhook URL.
var DingDingUrl = "https://oapi.dingtalk.com/robot/send?access_token=c74ed8c3a605f20838dd6278daa43f733a6fa077166c10bb05e80d173ec32613"

// PostDingDing sends a message to DingTalk.
func PostDingDing(text string, atAll string) error {
	fmt.Println()
	fmt.Println(text)
	body := "{\"at\":{\"isAtAll\":" + atAll + "},\"text\":{\"content\":\"" + text + "\"},\"msgtype\":\"text\"}"
	res, err := http.Post(
		DingDingUrl,
		JsonType,
		bytes.NewBuffer([]byte(body)))
	if err != nil {
		return fmt.Errorf("http post to DingDing failed: %w", err)
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("reading DingDing response body failed: %w", err)
	}
	fmt.Println("接口返回值：", string(content))
	return nil
}

// QYWXTestUrl is the WeCom webhook URL.
var QYWXTestUrl = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=3a5066fa-8218-4f2a-b0e7-e3d0eb4351bc"

// PostQYWX sends a message to WeCom.
func PostQYWX(text string) error {
	fmt.Println()
	fmt.Println(text)
	body := "{\"text\":{\"content\":\"" + text + "\"},\"msgtype\":\"text\"}"
	res, err := http.Post(
		QYWXTestUrl,
		JsonType,
		bytes.NewBuffer([]byte(body)))
	if err != nil {
		return fmt.Errorf("http post to QYWX failed: %w", err)
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("reading QYWX response body failed: %w", err)
	}
	fmt.Println("接口返回值：", string(content))
	return nil
}
