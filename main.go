package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
	//PostQYWX("测试消息。")
	RegularRemind()
}

// TimeArr is the schedule of reminder hours.
var TimeArr = [...]int{9, 10, 11, 13, 14, 15, 16, 17}

// IsWeekend returns true if the given weekday is Saturday or Sunday.
func IsWeekend(weekDay time.Weekday) bool {
	return weekDay == time.Saturday || weekDay == time.Sunday
}

// CalcNowNum determines the current reminder index based on the current hour and minute.
// Returns -1 if no more reminders are scheduled for today.
func CalcNowNum(nowHour int, nowMinute int) int {
	effectiveHour := nowHour
	if nowMinute == 59 {
		effectiveHour++
	}
	nowNum := -1
	for num, v := range TimeArr {
		if effectiveHour <= v {
			nowNum = num
			if effectiveHour == v && ((effectiveHour < 13 && nowMinute > 0) || (effectiveHour >= 13 && nowMinute > 30)) {
				nowNum++
			}
			break
		}
	}
	if nowNum > len(TimeArr)-1 {
		return -1
	}
	return nowNum
}

// CalcNextReminder returns the hour and minute strings for the next reminder
// given the reminder index.
func CalcNextReminder(nowNum int) (hour string, minute string) {
	if nowNum < 0 || nowNum >= len(TimeArr) {
		return "", ""
	}
	t := TimeArr[nowNum]
	hour = strconv.Itoa(t)
	if t < 12 {
		minute = "0"
	} else {
		minute = "30"
	}
	return hour, minute
}

func RegularRemind() {
	fmt.Println("钉钉喝水提醒小助手 ver_0.3")
	fmt.Println("最后更新时间:2022年8月30日09:08:44")
	weekDay := time.Now().Weekday()
	if IsWeekend(weekDay) {
		fmt.Println("周末就别加班了啊靓仔！")
		select {}
	}
	nowNum := CalcNowNum(time.Now().Hour(), time.Now().Minute())
	fmt.Println("Now:", time.Now().Hour(), time.Now().Minute())
	if nowNum == -1 {
		return
	}
	maxNum := len(TimeArr) - 1
	hour, minute := CalcNextReminder(nowNum)
	c := cron.New(cron.WithSeconds())
	fmt.Println("Next:", hour, minute)
	c.AddFunc("00 * * * * ?", func() {
		now := time.Now()
		fmt.Println("现在时间：", now.Hour(), ":", now.Minute())
		text := ""
		if strconv.Itoa(now.Minute()) == minute &&
			strconv.Itoa(now.Hour()) == hour {
			text = "喝水提醒小助手提醒您，该喝今天的第" + strconv.Itoa(nowNum+1) + "杯水了。"
			PostQYWX(text)
			fmt.Println("已发送")
			if nowNum == maxNum {
				c.Stop()
			}
			nowNum++
			hour, minute = CalcNextReminder(nowNum)
			fmt.Println("Next:", hour, minute)
		}
	})
	c.Start()
	select {}
}

// JsonType
var JsonType = "application/json;charset=utf-8"

// 钉钉Url
var DingDingUrl = "https://oapi.dingtalk.com/robot/send?access_token=c74ed8c3a605f20838dd6278daa43f733a6fa077166c10bb05e80d173ec32613"

// 向钉钉发送消息
func PostDingDing(text string, atAll string) {
	fmt.Println()
	fmt.Println(text)
	body := "{\"at\":{\"isAtAll\":" + atAll + "},\"text\":{\"content\":\"" + text + "\"},\"msgtype\":\"text\"}"
	res, err := http.Post(
		DingDingUrl,
		JsonType,
		bytes.NewBuffer([]byte(body)))
	if err != nil {
		fmt.Println("Error!\n", err.Error())
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error!\n", err.Error())
	}
	fmt.Println("接口返回值：", string(content))
}

// 企业微信Url
var QYWXTestUrl = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=3a5066fa-8218-4f2a-b0e7-e3d0eb4351bc"

// 向企业微信发送消息
func PostQYWX(text string) {
	fmt.Println()
	fmt.Println(text)
	body := "{\"text\":{\"content\":\"" + text + "\"},\"msgtype\":\"text\"}"
	res, err := http.Post(
		QYWXTestUrl,
		JsonType,
		bytes.NewBuffer([]byte(body)))
	if err != nil {
		fmt.Println("Error!\n", err.Error())
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error!\n", err.Error())
	}
	fmt.Println("接口返回值：", string(content))
}
