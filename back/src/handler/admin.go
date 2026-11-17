package handler

import (
	"errors"
	"log/slog"
	"net/http"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	hutil "zsxyww.com/wts/handler/handlerUtilities"
	"zsxyww.com/wts/handler/logic"
	"zsxyww.com/wts/model/sqlc"
)

func KVStore(i echo.Context) error {
	c := i.(*hutil.WtsCtx)

	var res hutil.KVResponse

	id := i.Response().Header().Get(echo.HeaderXRequestID)

	var u *hutil.WtsJWT

	slog.Info("收到HTTP请求", "id", id, "URI", i.Request().URL.String(), "from", i.RealIP(), "method", i.Request().Method, "user_agent", i.Request().UserAgent())
	slog.Debug("具体的请求信息", "id", id, "headers", i.Request().Header, "query_params", i.Request().URL.Query(), "body", i.Get("body"))

	//校验权限
	if !c.Cfg.Debug.SkipJWTAuth {
		u = i.Get("jwt").(*jwt.Token).Claims.(*hutil.WtsJWT)
		if !hutil.IsAdmin(u.Access) {
			res.Success = false
			res.ErrType = hutil.ErrAuth
			res.Msg = "only admin users can access this API"
			return i.JSON(403, res)
		}
		slog.Debug("鉴权已通过", "id", id, "Content", u)
	} else {
		slog.Info("已跳过JWT验证", "id", id)
		u = &hutil.WtsJWT{OpenID: "system", Access: sqlc.WtsAccessDev}
	}

	// 绑定请求体
	r := hutil.KVStoreRequest{}
	if err := i.Bind(&r); err != nil {
		res.Success = false
		res.ErrType = hutil.ErrReq
		res.Msg = "invalid request body"
		return i.JSON(400, res)
	}

	// var err error

	switch i.Request().Method {
	case http.MethodGet:
		key := r.Key

		if key == "" {
			res.Success = false
			res.Code = 400
			res.Msg = "key is required"
			res.ErrType = hutil.ErrReq
		}

		value, err := logic.KVGet(c, key, u.OpenID)
		if err == nil && value == "" {
			err = errors.New("key not found")
			res.Success = false
			res.Code = 404
			res.Msg = "key not found"
			res.ErrType = hutil.ErrReq
		}
		if err != nil {
			res.Success = false
			res.Code = 500
			res.Msg = err.Error()
			res.ErrType = hutil.ErrDB
		}
	case http.MethodPut:
		key, value := r.Key, r.Value
		if key == "" || value == "" {
			res.Success = false
			res.Code = 400
			res.Msg = "key and value is required"
			res.ErrType = hutil.ErrReq

		}

		err := logic.KVPut(c, key, value, u.OpenID)
		if err != nil {
			res.Success = false
			res.Code = 500
			res.Msg = err.Error()
			res.ErrType = hutil.ErrDB
		}
	case http.MethodDelete:
		key := r.Key
		if key == "" {
			res.Success = false
			res.Code = 400
			res.Msg = "key is required"
			res.ErrType = hutil.ErrReq
		}

		err := logic.KVDelete(c, key, u.OpenID)
		if err != nil {
			res.Success = false
			res.Code = 500
			res.Msg = err.Error()
			res.ErrType = hutil.ErrDB
		}
	default:
		res.Success = false
		res.Code = 405
		res.Msg = "method not allowed"
		res.ErrType = hutil.ErrReq

	}
	if !res.Success {
		return i.JSON(res.Code, res)
	}
	res.Success = true
	return i.JSON(200, res)

}
