package qqbot

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"zsxyww.com/wts/pkg/tjson"
)

func GetAccessTokenWithConfig(cfg GetAccessTokenCfg) func(req GetAccessTokenReq) (GetAccessTokenRes, error) {
	if cfg.Ctx == nil {
		cfg.Ctx = context.Background()
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &client
	}
	return func(req GetAccessTokenReq) (GetAccessTokenRes, error) {
		var e QQBotError
		ctx := cfg.Ctx

		//构造请求体
		body, err := tjson.Marshal(req)
		if err != nil {
			e.Scope = "client"
			e.Message = "序列化请求体失败：" + err.Error()
			return GetAccessTokenRes{}, e
		}

		r, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.URL, bytes.NewReader(body))
		if err != nil {
			e.Scope = "client"
			e.Message = "初始化HTTP请求失败:" + err.Error()
			return GetAccessTokenRes{}, e
		}
		r.Header.Set("Accept", "application/json")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("User-Agent", "wts QQBot SDK")

		res, err := cfg.HTTPClient.Do(r)
		if err != nil {
			e.Scope = "client"
			e.Message = "执行HTTP请求失败：" + err.Error()
			return GetAccessTokenRes{}, e
		}

		bodyBytes, err := io.ReadAll(res.Body)
		if err != nil {
			e.Scope = "client"
			e.Message = "读取HTTP响应体失败：" + err.Error()
			res.Body.Close()
			return GetAccessTokenRes{}, e
		}
		defer res.Body.Close()

		//官方文档说即使是业务逻辑错误也会返回200，所以不是200的情况单独处理一下
		if res.StatusCode != http.StatusOK {
			e.Scope = "api"
			e.Code = res.StatusCode
			e.Message = "\n" + "返回信息：" + string(bodyBytes) + "\n"
			return GetAccessTokenRes{}, e
		}

		var successRes GetAccessTokenRes
		var failedRes GetAccessTokenResFailed

		if !isQQBusinessStatusCode(res.StatusCode) {
			goto GetAccessTokenAPIFailed
		}
		if err := tjson.Unmarshal(bodyBytes, &successRes); err == nil && (successRes.AccessToken.Present && successRes.ExpiresIn.Present && successRes.AccessToken.Value != "" && successRes.ExpiresIn.Value != "") {
			return successRes, nil
		}
		if err := tjson.Unmarshal(bodyBytes, &failedRes); err == nil && (failedRes.Code.Present && failedRes.Code.Value != "") {
			e.Scope = "business"
			codeInt, _ := failedRes.Code.Value.Int64()
			e.Code = int(codeInt)
			e.Message = failedRes.Message.Value
			return GetAccessTokenRes{}, e
		}

	GetAccessTokenAPIFailed:
		e.Scope = "api"
		e.Message = "无法解析QQBot API返回内容: " + string(bodyBytes)
		return GetAccessTokenRes{}, e
	}

}

func SendGroupMessageWithConfig(cfg SendGroupMessageCfg) func(req SendGroupMessageReq) (SendGroupMessageRes, error) {
	if cfg.Ctx == nil {
		cfg.Ctx = context.Background()
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &client
	}

	return func(req SendGroupMessageReq) (SendGroupMessageRes, error) {
		var e QQBotError
		var ctx = cfg.Ctx

		groupOpenID := req.GroupOpenID
		cfg.URL = strings.Replace(cfg.URL, "{group_openid}", groupOpenID, 1)

		body, err := tjson.Marshal(req)
		if err != nil {
			e.Scope = "client"
			e.Message = "序列化请求体失败：" + err.Error()
			return SendGroupMessageRes{}, e
		}

		r, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.URL, bytes.NewReader(body))
		if err != nil {
			e.Scope = "client"
			e.Message = "初始化HTTP请求失败: " + err.Error()
			return SendGroupMessageRes{}, e
		}
		r.Header.Set("Accept", "application/json")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("User-Agent", "wts QQBot SDK")
		tokenMu.Lock()
		r.Header.Set("Authorization", "Bearer "+accessToken)
		tokenMu.Unlock()

		res, err := cfg.HTTPClient.Do(r)
		if err != nil {
			e.Scope = "client"
			e.Message = "发送HTTP请求失败: " + err.Error()
			return SendGroupMessageRes{}, e
		}
		bodyBytes, err := io.ReadAll(res.Body)
		if err != nil {
			e.Scope = "client"
			e.Message = "读取HTTP响应体失败：" + err.Error()
			res.Body.Close()
			return SendGroupMessageRes{}, e
		}
		defer res.Body.Close()

		var successRes SendGroupMessageRes
		var failedRes APIFailedRes
		if !isQQBusinessStatusCode(res.StatusCode) {
			goto SendGroupMessageAPIFailed
		}
		if err := tjson.Unmarshal(bodyBytes, &successRes); err == nil && successRes.ID.Present && successRes.ID.Value != "" {
			return successRes, nil
		}
		if err := tjson.Unmarshal(bodyBytes, &failedRes); err == nil && failedRes.ErrCode.Present && failedRes.ErrCode.Value != "" {
			e.Scope = "business"
			codeInt, _ := failedRes.ErrCode.Value.Int64()
			e.Code = int(codeInt)
			e.Message = failedRes.Message.Value + " TraceID: " + failedRes.TraceID.Value
			return SendGroupMessageRes{}, e
		}

	SendGroupMessageAPIFailed:
		e.Scope = "api"
		e.Message = "无法解析QQBot API返回内容: " + string(bodyBytes)
		return SendGroupMessageRes{}, e
	}
}
