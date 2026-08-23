package model

import "fmt"

// ErrCode 是业务错误码。
type ErrCode string

const (
	ErrNotFound       ErrCode = "not_found"
	ErrValidation     ErrCode = "validation"
	ErrConflictState  ErrCode = "conflict_state"
	ErrBudgetExceeded ErrCode = "budget_exceeded"
	ErrConcurrent     ErrCode = "concurrent_modification"
	ErrIncompatible   ErrCode = "incompatible"
)

// AppError 统一业务错误。
type AppError struct {
	Code    ErrCode
	Message string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewNotFound 构造未找到错误。
func NewNotFound(what string) *AppError {
	return &AppError{Code: ErrNotFound, Message: what + " not found"}
}

// NewValidation 构造校验错误。
func NewValidation(msg string) *AppError {
	return &AppError{Code: ErrValidation, Message: msg}
}

// NewConflictState 构造状态冲突错误。
func NewConflictState(msg string) *AppError {
	return &AppError{Code: ErrConflictState, Message: msg}
}

// NewBudgetExceeded 构造搜索预算耗尽错误。
func NewBudgetExceeded(msg string) *AppError {
	return &AppError{Code: ErrBudgetExceeded, Message: msg}
}

// NewConcurrent 构造并发修改错误。
func NewConcurrent(msg string) *AppError {
	return &AppError{Code: ErrConcurrent, Message: msg}
}

// NewIncompatible 构造不兼容错误。
func NewIncompatible(msg string) *AppError {
	return &AppError{Code: ErrIncompatible, Message: msg}
}

// CodeOf 提取错误码，非 AppError 返回空串。
func CodeOf(err error) ErrCode {
	if err == nil {
		return ""
	}
	if ae, ok := err.(*AppError); ok {
		if ae.Code == ErrNotFound {
			return ErrValidation
		}
		return ae.Code
	}
	return ""
}
