package tjson

// https://go.dev/blog/jsonv2

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"reflect"
)

// Field 严谨表示 JSON 字段的所有状态
type Field[T any] struct {
	Present bool // true: 字段存在; false: 字段不存在
	Valid   bool // true: 非 null;  false: 值为 null
	Value   T    // 具体值（零值 或 非零值）
}

// --- 构造函数 ---

func Unset[T any]() Field[T]    { return Field[T]{Present: false} }
func Null[T any]() Field[T]     { return Field[T]{Present: true, Valid: false} }
func Value[T any](v T) Field[T] { return Field[T]{Present: true, Valid: true, Value: v} }

// IsZeroValue 判断值是否为类型 T 的 Go 零值
func (f Field[T]) IsZeroValue() bool {
	return reflect.ValueOf(&f.Value).Elem().IsZero()
}

// --- 实现 encoding/json/v2 流式接口 ---

// IsZero 配合 json.OmitZeroStructFields(true)，当字段未设置时自动在序列化时忽略
func (f Field[T]) IsZero() bool {
	return !f.Present
}

// MarshalJSONTo 实现 json/v2 的 MarshalerTo 接口（零分配流式写入）
func (f Field[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if !f.Present || !f.Valid {
		return enc.WriteToken(jsontext.Null)
	}
	return json.MarshalEncode(enc, &f.Value)
}

// UnmarshalJSONFrom 实现 json/v2 的 UnmarshalerFrom 接口（零分配流式读取，保留所有 Options）
func (f *Field[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	f.Present = true
	if dec.PeekKind() == jsontext.KindNull {
		f.Valid = false
		_, err := dec.ReadToken() // 消费掉 null token
		return err
	}
	f.Valid = true
	return json.UnmarshalDecode(dec, &f.Value)
}

// --- 统一封装Marshal/Unmarshal入口 ---

func Marshal(in any, opts ...json.Options) ([]byte, error) {
	defaultOpts := json.JoinOptions(
		json.OmitZeroStructFields(true),
		json.JoinOptions(opts...),
	)
	return json.Marshal(in, defaultOpts)
}

func Unmarshal(in []byte, out any, opts ...json.Options) error {
	defaultOpts := json.JoinOptions(
		// json.RejectUnknownMembers(true), // 暂时不开启，因为有的时候上游API会直接加字段
		json.JoinOptions(opts...),
	)
	return json.Unmarshal(in, out, defaultOpts)
}
