package qqbot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	. "zsxyww.com/wts/pkg/tjson"
)

// SDK通用的错误类型
type QQBotError struct {
	// scope是本SDK的自定义标识，用于区分错误来源
	// Scope = "client" 表示错误来源于客户端，例如网络请求失败等
	// Scope = "api" 表示错误来源于QQBot API，例如返回400,500等HTTP错误码
	// Scope = "business" 表示错误来源于业务逻辑，QQ对业务逻辑错误会返回200，这里封装一下
	Scope   string `json:"scope"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e QQBotError) Error() string {
	switch e.Scope {
	case "client":
		return fmt.Sprintf("请求错误: %s", e.Message)
	case "api":
		return fmt.Sprintf("QQBot API错误: %s (HTTP %d)", e.Message, e.Code)
	case "business":
		return fmt.Sprintf("业务逻辑错误: %s (%d)", e.Message, e.Code)
	default:
		return fmt.Sprintf("未知错误: %s", e.Message)
	}
}

// GetAccessToken专用结构

// https://api.bot.qq.com/app/getAppAccessToken

type GetAccessTokenReq struct {
	AppID        Field[string] `json:"appId"`
	ClientSecret Field[string] `json:"clientSecret"`
}

type GetAccessTokenRes struct {
	AccessToken Field[string]      `json:"access_token"`
	ExpiresIn   Field[json.Number] `json:"expires_in"`
}

type GetAccessTokenResFailed struct {
	Code    Field[json.Number] `json:"code"`
	Message Field[string]      `json:"message"`
}

type GetAccessTokenCfg struct {
	URL        string
	Ctx        context.Context
	HTTPClient *http.Client
}

// 其它API通用错误结构

// https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/api-call-guide.html

type APIFailedRes struct {
	ErrCode Field[json.Number] `json:"err_code"`
	Message Field[string]      `json:"message"`
	TraceID Field[string]      `json:"trace_id"`
}

func APIStatusCode(code int) string {
	switch code {
	case 200, 204:
		return "OK"
	case 201, 202:
		return "异步操作成功，请处理error body"
	case 401:
		return "未认证"
	case 404:
		return "没有该API"
	case 405:
		return "方法不被允许"
	case 429:
		return "请求过于频繁"
	case 500, 504:
		return "服务器错误"
	default:
		return "Unknown Status Code"
	}
}

func isQQBusinessStatusCode(code int) bool {
	a := []int{
		200, 204,
		201, 202,
		401, 404, 405, 429, 500, 504,
	}
	return slices.Contains(a, code)
}

// 发送群消息

// https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html

type SendGroupMessageReq struct {
	MsgType     Field[int]    `json:"msg_type"` //在我们的业务逻辑中, msg_type一般都是0
	Content     Field[string] `json:"content"`
	GroupOpenID string
}

type SendGroupMessageRes struct {
	ID        Field[string]    `json:"id"`
	Timestamp Field[time.Time] `json:"timestamp"`
	ExtInfo   Field[struct {
		RefIdx Field[string] `json:"ref_idx"`
	}] `json:"ext_info"`
}

type SendGroupMessageCfg struct {
	URL        string
	Ctx        context.Context
	HTTPClient *http.Client
}
