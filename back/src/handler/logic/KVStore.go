package logic

import (
	"errors"

	"github.com/jackc/pgx/v5"
	hutil "zsxyww.com/wts/handler/handlerUtilities"
	"zsxyww.com/wts/model/sqlc"
)

func KVGet(c *hutil.WtsCtx, key string, who string) (string, error) {
	ctx := c.Request().Context()
	var value string
	err := c.DB.DoQuery(ctx, who, func(q *sqlc.Queries) error {
		v, e := q.KVGet(ctx, key)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return nil // 未配置视为空，不视为错误
			}
			return e
		}
		value = v
		return nil
	})
	return value, err
}

func KVPut(c *hutil.WtsCtx, key string, value string, who string) error {
	ctx := c.Request().Context()
	err := c.DB.DoQuery(ctx, who, func(q *sqlc.Queries) error {
		return q.KVPut(ctx, sqlc.KVPutParams{
			Key:   key,
			Value: value,
		})
	})
	return err
}

func KVDelete(c *hutil.WtsCtx, key string, who string) error {
	ctx := c.Request().Context()
	err := c.DB.DoQuery(ctx, who, func(q *sqlc.Queries) error {
		return q.KVDelete(ctx, key)
	})
	return err
}
