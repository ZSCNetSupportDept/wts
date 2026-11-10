package qqbot

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"zsxyww.com/wts/config"
)

const (
	QQBOT_BASE_URL               = "https://api.bot.qq.com"
	QQBOT_GET_ACCESS_TOKEN_URL   = "https://api.bot.qq.com/app/getAppAccessToken"
	QQBOT_SEND_GROUP_MESSAGE_URL = QQBOT_BASE_URL + "/v2/groups/{group_openid}/messages"
)

var client http.Client

var accessToken string

var tokenMu sync.RWMutex

var GetAccessToken func(req GetAccessTokenReq) (GetAccessTokenRes, error)

var SendGroupMessage func(req SendGroupMessageReq) (SendGroupMessageRes, error)

func Setup(cfg *config.Config) {

	slog.Info("初始化QQBot SDK")

	client = http.Client{
		Timeout:   30 * time.Second,
		Transport: http.DefaultTransport.(*http.Transport).Clone(),
	}

	refreshTokenOnce(cfg.QQBot.AppID, cfg.QQBot.AppSecret)
	go refreshToken(cfg.QQBot.AppID, cfg.QQBot.AppSecret)

	GetAccessToken = GetAccessTokenWithConfig(GetAccessTokenCfg{
		URL:        QQBOT_GET_ACCESS_TOKEN_URL,
		HTTPClient: &client,
		Ctx:        context.Background(),
	})

	SendGroupMessage = SendGroupMessageWithConfig(SendGroupMessageCfg{
		URL:        QQBOT_SEND_GROUP_MESSAGE_URL,
		HTTPClient: &client,
		Ctx:        context.Background(),
	})

}
