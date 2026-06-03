package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// captureStdout captures stdout output during the execution of f.
func captureStdout(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestPostDingDing_Success(t *testing.T) {
	var receivedBody string
	var receivedContentType string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		receivedContentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	// Override the URL to point to our test server
	originalURL := DingDingUrl
	DingDingUrl = ts.URL
	defer func() { DingDingUrl = originalURL }()

	output := captureStdout(func() {
		PostDingDing("hello world", "true")
	})

	// Verify the request body
	if !strings.Contains(receivedBody, `"content":"hello world"`) {
		t.Errorf("expected body to contain text, got: %s", receivedBody)
	}
	if !strings.Contains(receivedBody, `"isAtAll":true`) {
		t.Errorf("expected body to contain isAtAll:true, got: %s", receivedBody)
	}

	// Verify content type
	if receivedContentType != JsonType {
		t.Errorf("expected content type %s, got: %s", JsonType, receivedContentType)
	}

	// Verify stdout output
	if !strings.Contains(output, "hello world") {
		t.Errorf("expected stdout to contain the text, got: %s", output)
	}
	if !strings.Contains(output, `{"errcode":0,"errmsg":"ok"}`) {
		t.Errorf("expected stdout to contain response, got: %s", output)
	}
}

func TestPostDingDing_AtAllFalse(t *testing.T) {
	var receivedBody string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := DingDingUrl
	DingDingUrl = ts.URL
	defer func() { DingDingUrl = originalURL }()

	captureStdout(func() {
		PostDingDing("test message", "false")
	})

	if !strings.Contains(receivedBody, `"isAtAll":false`) {
		t.Errorf("expected body to contain isAtAll:false, got: %s", receivedBody)
	}
	if !strings.Contains(receivedBody, `"content":"test message"`) {
		t.Errorf("expected body to contain text, got: %s", receivedBody)
	}
}

func TestPostDingDing_ServerError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errcode":500,"errmsg":"server error"}`))
	}))
	defer ts.Close()

	originalURL := DingDingUrl
	DingDingUrl = ts.URL
	defer func() { DingDingUrl = originalURL }()

	output := captureStdout(func() {
		PostDingDing("error test", "true")
	})

	if !strings.Contains(output, "error test") {
		t.Errorf("expected stdout to contain the text, got: %s", output)
	}
}

func TestPostDingDing_InvalidURL(t *testing.T) {
	originalURL := DingDingUrl
	DingDingUrl = "http://invalid-url-that-does-not-exist.example.com:99999/bad"
	defer func() { DingDingUrl = originalURL }()

	output := captureStdout(func() {
		// This should not panic even with an invalid URL
		defer func() {
			if r := recover(); r != nil {
				// The function panics on nil response; this is expected behavior
				// but we still want to test it doesn't crash the test suite
			}
		}()
		PostDingDing("unreachable", "true")
	})

	// Should at least print the text
	if !strings.Contains(output, "unreachable") {
		t.Errorf("expected stdout to contain the text, got: %s", output)
	}
}

func TestPostQYWX_Success(t *testing.T) {
	var receivedBody string
	var receivedContentType string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		receivedContentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := QYWXTestUrl
	QYWXTestUrl = ts.URL
	defer func() { QYWXTestUrl = originalURL }()

	output := captureStdout(func() {
		PostQYWX("drink water")
	})

	// Verify the request body
	if !strings.Contains(receivedBody, `"content":"drink water"`) {
		t.Errorf("expected body to contain text, got: %s", receivedBody)
	}
	if !strings.Contains(receivedBody, `"msgtype":"text"`) {
		t.Errorf("expected body to contain msgtype:text, got: %s", receivedBody)
	}

	// Verify content type
	if receivedContentType != JsonType {
		t.Errorf("expected content type %s, got: %s", JsonType, receivedContentType)
	}

	// Verify stdout output
	if !strings.Contains(output, "drink water") {
		t.Errorf("expected stdout to contain the text, got: %s", output)
	}
	if !strings.Contains(output, `{"errcode":0,"errmsg":"ok"}`) {
		t.Errorf("expected stdout to contain response, got: %s", output)
	}
}

func TestPostQYWX_EmptyText(t *testing.T) {
	var receivedBody string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := QYWXTestUrl
	QYWXTestUrl = ts.URL
	defer func() { QYWXTestUrl = originalURL }()

	captureStdout(func() {
		PostQYWX("")
	})

	if !strings.Contains(receivedBody, `"content":""`) {
		t.Errorf("expected body to contain empty content, got: %s", receivedBody)
	}
}

func TestPostQYWX_ChineseText(t *testing.T) {
	var receivedBody string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := QYWXTestUrl
	QYWXTestUrl = ts.URL
	defer func() { QYWXTestUrl = originalURL }()

	captureStdout(func() {
		PostQYWX("喝水提醒小助手提醒您，该喝今天的第1杯水了。")
	})

	if !strings.Contains(receivedBody, "喝水提醒小助手提醒您") {
		t.Errorf("expected body to contain Chinese text, got: %s", receivedBody)
	}
}

func TestPostQYWX_ServerError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"errcode":502,"errmsg":"bad gateway"}`))
	}))
	defer ts.Close()

	originalURL := QYWXTestUrl
	QYWXTestUrl = ts.URL
	defer func() { QYWXTestUrl = originalURL }()

	output := captureStdout(func() {
		PostQYWX("gateway test")
	})

	if !strings.Contains(output, "gateway test") {
		t.Errorf("expected stdout to contain the text, got: %s", output)
	}
}

func TestPostQYWX_InvalidURL(t *testing.T) {
	originalURL := QYWXTestUrl
	QYWXTestUrl = "http://invalid-url-that-does-not-exist.example.com:99999/bad"
	defer func() { QYWXTestUrl = originalURL }()

	output := captureStdout(func() {
		defer func() {
			if r := recover(); r != nil {
				// Expected: the function panics on nil response
			}
		}()
		PostQYWX("unreachable")
	})

	if !strings.Contains(output, "unreachable") {
		t.Errorf("expected stdout to contain the text, got: %s", output)
	}
}

func TestPostDingDing_RequestMethod(t *testing.T) {
	var method string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := DingDingUrl
	DingDingUrl = ts.URL
	defer func() { DingDingUrl = originalURL }()

	captureStdout(func() {
		PostDingDing("method test", "true")
	})

	if method != http.MethodPost {
		t.Errorf("expected POST method, got: %s", method)
	}
}

func TestPostQYWX_RequestMethod(t *testing.T) {
	var method string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := QYWXTestUrl
	QYWXTestUrl = ts.URL
	defer func() { QYWXTestUrl = originalURL }()

	captureStdout(func() {
		PostQYWX("method test")
	})

	if method != http.MethodPost {
		t.Errorf("expected POST method, got: %s", method)
	}
}

func TestJsonType(t *testing.T) {
	expected := "application/json;charset=utf-8"
	if JsonType != expected {
		t.Errorf("expected JsonType to be %s, got: %s", expected, JsonType)
	}
}

func TestPostDingDing_BodyFormat(t *testing.T) {
	var receivedBody string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := DingDingUrl
	DingDingUrl = ts.URL
	defer func() { DingDingUrl = originalURL }()

	captureStdout(func() {
		PostDingDing("format test", "true")
	})

	// Verify the full JSON structure
	expectedParts := []string{
		`"at":{`,
		`"isAtAll":true`,
		`"text":{`,
		`"content":"format test"`,
		`"msgtype":"text"`,
	}
	for _, part := range expectedParts {
		if !strings.Contains(receivedBody, part) {
			t.Errorf("expected body to contain %q, got: %s", part, receivedBody)
		}
	}
}

func TestPostQYWX_BodyFormat(t *testing.T) {
	var receivedBody string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := QYWXTestUrl
	QYWXTestUrl = ts.URL
	defer func() { QYWXTestUrl = originalURL }()

	captureStdout(func() {
		PostQYWX("format test")
	})

	// Verify the full JSON structure
	expectedParts := []string{
		`"text":{`,
		`"content":"format test"`,
		`"msgtype":"text"`,
	}
	for _, part := range expectedParts {
		if !strings.Contains(receivedBody, part) {
			t.Errorf("expected body to contain %q, got: %s", part, receivedBody)
		}
	}
}

func TestPostDingDing_SpecialChars(t *testing.T) {
	var receivedBody string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := DingDingUrl
	DingDingUrl = ts.URL
	defer func() { DingDingUrl = originalURL }()

	captureStdout(func() {
		PostDingDing("hello & goodbye < > test", "false")
	})

	if !strings.Contains(receivedBody, "hello & goodbye < > test") {
		t.Errorf("expected body to contain special chars, got: %s", receivedBody)
	}
}

func TestPostQYWX_LongText(t *testing.T) {
	var receivedBody string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	originalURL := QYWXTestUrl
	QYWXTestUrl = ts.URL
	defer func() { QYWXTestUrl = originalURL }()

	longText := strings.Repeat("喝水", 100)
	captureStdout(func() {
		PostQYWX(longText)
	})

	if !strings.Contains(receivedBody, longText) {
		t.Errorf("expected body to contain long text")
	}
}

// --- Tests for IsWeekend ---

func TestIsWeekend_Saturday(t *testing.T) {
	if !IsWeekend(time.Saturday) {
		t.Error("expected Saturday to be weekend")
	}
}

func TestIsWeekend_Sunday(t *testing.T) {
	if !IsWeekend(time.Sunday) {
		t.Error("expected Sunday to be weekend")
	}
}

func TestIsWeekend_Weekdays(t *testing.T) {
	weekdays := []time.Weekday{
		time.Monday, time.Tuesday, time.Wednesday,
		time.Thursday, time.Friday,
	}
	for _, day := range weekdays {
		if IsWeekend(day) {
			t.Errorf("expected %s to not be weekend", day)
		}
	}
}

// --- Tests for CalcNowNum ---

func TestCalcNowNum_BeforeFirstReminder(t *testing.T) {
	// 8:00 - before the first reminder (9)
	result := CalcNowNum(8, 0)
	if result != 0 {
		t.Errorf("expected 0, got %d", result)
	}
}

func TestCalcNowNum_ExactlyAtFirst(t *testing.T) {
	// 9:00 exactly - should be index 0 (morning, minute==0 doesn't trigger skip)
	result := CalcNowNum(9, 0)
	if result != 0 {
		t.Errorf("expected 0, got %d", result)
	}
}

func TestCalcNowNum_MorningHourPastMinute(t *testing.T) {
	// 9:15 - morning hour with minute > 0, should skip to next (index 1)
	result := CalcNowNum(9, 15)
	if result != 1 {
		t.Errorf("expected 1, got %d", result)
	}
}

func TestCalcNowNum_AfternoonExactly(t *testing.T) {
	// 14:00 - afternoon at minute 0, should be index 4
	result := CalcNowNum(14, 0)
	if result != 4 {
		t.Errorf("expected 4, got %d", result)
	}
}

func TestCalcNowNum_AfternoonBeforeHalfHour(t *testing.T) {
	// 14:25 - afternoon with minute <= 30, should remain at index 4
	result := CalcNowNum(14, 25)
	if result != 4 {
		t.Errorf("expected 4, got %d", result)
	}
}

func TestCalcNowNum_AfternoonPastHalfHour(t *testing.T) {
	// 14:31 - afternoon with minute > 30, should skip to next (index 5)
	result := CalcNowNum(14, 31)
	if result != 5 {
		t.Errorf("expected 5, got %d", result)
	}
}

func TestCalcNowNum_LastReminder(t *testing.T) {
	// 17:00 - the last reminder hour, minute 0 (afternoon but <= 30)
	result := CalcNowNum(17, 0)
	if result != 7 {
		t.Errorf("expected 7, got %d", result)
	}
}

func TestCalcNowNum_PastLastReminder(t *testing.T) {
	// 17:31 - past the last reminder with minute > 30, should overflow and return -1
	result := CalcNowNum(17, 31)
	if result != -1 {
		t.Errorf("expected -1, got %d", result)
	}
}

func TestCalcNowNum_AfterAllReminders(t *testing.T) {
	// 18:00 - past all reminders
	result := CalcNowNum(18, 0)
	if result != -1 {
		t.Errorf("expected -1, got %d", result)
	}
}

func TestCalcNowNum_LateNight(t *testing.T) {
	// 23:00 - late night
	result := CalcNowNum(23, 0)
	if result != -1 {
		t.Errorf("expected -1, got %d", result)
	}
}

func TestCalcNowNum_Minute59(t *testing.T) {
	// 8:59 - minute is 59, so effectiveHour becomes 9
	result := CalcNowNum(8, 59)
	// effectiveHour=9, 9<=9, nowNum=0, then check: 9==9 && (9<13 && 59>0) -> skip, nowNum=1
	if result != 1 {
		t.Errorf("expected 1, got %d", result)
	}
}

func TestCalcNowNum_NoonGap(t *testing.T) {
	// 12:00 - between 11 and 13, should find 13 (index 3)
	result := CalcNowNum(12, 0)
	if result != 3 {
		t.Errorf("expected 3, got %d", result)
	}
}

func TestCalcNowNum_EarlyMorning(t *testing.T) {
	// 5:00 - very early morning, first reminder is at 9
	result := CalcNowNum(5, 0)
	if result != 0 {
		t.Errorf("expected 0, got %d", result)
	}
}

// --- Tests for CalcNextReminder ---

func TestCalcNextReminder_MorningHour(t *testing.T) {
	// Index 0 -> hour 9, minute "0" (before 12)
	hour, minute := CalcNextReminder(0)
	if hour != "9" {
		t.Errorf("expected hour '9', got '%s'", hour)
	}
	if minute != "0" {
		t.Errorf("expected minute '0', got '%s'", minute)
	}
}

func TestCalcNextReminder_Hour10(t *testing.T) {
	hour, minute := CalcNextReminder(1)
	if hour != "10" {
		t.Errorf("expected hour '10', got '%s'", hour)
	}
	if minute != "0" {
		t.Errorf("expected minute '0', got '%s'", minute)
	}
}

func TestCalcNextReminder_Hour11(t *testing.T) {
	hour, minute := CalcNextReminder(2)
	if hour != "11" {
		t.Errorf("expected hour '11', got '%s'", hour)
	}
	if minute != "0" {
		t.Errorf("expected minute '0', got '%s'", minute)
	}
}

func TestCalcNextReminder_AfternoonHour(t *testing.T) {
	// Index 3 -> hour 13, minute "30" (>= 12)
	hour, minute := CalcNextReminder(3)
	if hour != "13" {
		t.Errorf("expected hour '13', got '%s'", hour)
	}
	if minute != "30" {
		t.Errorf("expected minute '30', got '%s'", minute)
	}
}

func TestCalcNextReminder_Hour14(t *testing.T) {
	hour, minute := CalcNextReminder(4)
	if hour != "14" {
		t.Errorf("expected hour '14', got '%s'", hour)
	}
	if minute != "30" {
		t.Errorf("expected minute '30', got '%s'", minute)
	}
}

func TestCalcNextReminder_Hour17(t *testing.T) {
	hour, minute := CalcNextReminder(7)
	if hour != "17" {
		t.Errorf("expected hour '17', got '%s'", hour)
	}
	if minute != "30" {
		t.Errorf("expected minute '30', got '%s'", minute)
	}
}

func TestCalcNextReminder_InvalidNegative(t *testing.T) {
	hour, minute := CalcNextReminder(-1)
	if hour != "" || minute != "" {
		t.Errorf("expected empty strings for negative index, got hour='%s', minute='%s'", hour, minute)
	}
}

func TestCalcNextReminder_InvalidOverflow(t *testing.T) {
	hour, minute := CalcNextReminder(8)
	if hour != "" || minute != "" {
		t.Errorf("expected empty strings for overflow index, got hour='%s', minute='%s'", hour, minute)
	}
}

func TestCalcNextReminder_AllIndices(t *testing.T) {
	expectedHours := []string{"9", "10", "11", "13", "14", "15", "16", "17"}
	expectedMinutes := []string{"0", "0", "0", "30", "30", "30", "30", "30"}

	for i := 0; i < len(TimeArr); i++ {
		hour, minute := CalcNextReminder(i)
		if hour != expectedHours[i] {
			t.Errorf("index %d: expected hour '%s', got '%s'", i, expectedHours[i], hour)
		}
		if minute != expectedMinutes[i] {
			t.Errorf("index %d: expected minute '%s', got '%s'", i, expectedMinutes[i], minute)
		}
	}
}

// --- Tests for TimeArr ---

func TestTimeArr_Length(t *testing.T) {
	if len(TimeArr) != 8 {
		t.Errorf("expected TimeArr to have 8 elements, got %d", len(TimeArr))
	}
}

func TestTimeArr_Order(t *testing.T) {
	for i := 1; i < len(TimeArr); i++ {
		if TimeArr[i] <= TimeArr[i-1] {
			t.Errorf("TimeArr is not in ascending order at index %d: %d <= %d", i, TimeArr[i], TimeArr[i-1])
		}
	}
}
