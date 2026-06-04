package agent

import "errors"

var (
	ErrRequestCancelled = errors.New("用户取消了请求")
	ErrSessionBusy      = errors.New("会话正在处理另一个请求")
	ErrEmptyPrompt      = errors.New("提示内容为空")
	ErrSessionMissing   = errors.New("缺少会话 ID")
)
