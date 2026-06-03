package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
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
	minute := minuteForHour(_time)
	hour := strconv.Itoa(_time)
	fmt.Println("Next:", hour, minute)
	c.AddFunc("00 * * * * ?", func() {
		now := time.Now()
		fmt.Println("现在时间：", now.Hour(), ":", now.Minute())
		if strconv.Itoa(now.Minute()) == minute &&
			strconv.Itoa(now.Hour()) == hour {
			text := "喝水提醒小助手提醒您，该喝今天的第" + strconv.Itoa(nowNum+1) + "杯水了。"
			PostQYWX(text)
			fmt.Println("已发送")
			if nowNum == maxNum {
				c.Stop()
			}
			nowNum++
			_time = timeArr[nowNum]
			hour = strconv.Itoa(_time)
			minute = minuteForHour(_time)
			fmt.Println("Next:", hour, minute)
		}
	})
	c.Start()
	select {}
}
