package qqbot

import (
	"log/slog"
	"time"

	. "zsxyww.com/wts/pkg/tjson"
)

// https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/access-token.html#%E8%8E%B7%E5%8F%96-access-token
func refreshToken(appID, appSecret string) {
	sleepTime := 1 * time.Second
	for {
		time.Sleep(sleepTime)
		sleepTime = refreshTokenOnce(appID, appSecret)
	}
}

func refreshTokenOnce(id, secret string) time.Duration {

	res, err := GetAccessToken(GetAccessTokenReq{
		AppID:        Value(id),
		ClientSecret: Value(secret),
	})
	if err != nil {
		slog.Error("刷新QQBot SDK accessToken失败", "error", err)
		return 5 * time.Second
	}

	tokenMu.Lock()
	accessToken = res.AccessToken.Value
	tokenMu.Unlock()
	expire, err := res.ExpiresIn.Value.Int64()
	if err != nil {
		slog.Error("解析QQBot SDK accessToken过期时间失败", "error", err)
		return 5 * time.Second
	}
	expiresIn := time.Duration(expire)*time.Second - 55*time.Second
	return expiresIn
}
