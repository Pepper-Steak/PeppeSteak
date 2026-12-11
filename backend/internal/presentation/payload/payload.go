// Package payload は HTTP の本文と生成された型の間の、コンテキストに依らない変換を定義する。
package payload

import "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"

// BodyRequired は JSON の本文がない要求に返すエラー（HTTP 422）。
func BodyRequired() error {
	return apperror.Invalid("body", "request.body_required", "request body is required")
}

// OptionalString は空文字を省略可能な項目の nil に変換する。
func OptionalString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
