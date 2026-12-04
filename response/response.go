package response

import "go.laravel.com/web"

type Envelope struct {
	Status  string `json:"status"`
	Code    int    `json:"code"`
	Error   *string `json:"error"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func OK(data any, message string) *web.Response {
	if data == nil {
		data = []any{}
	}
	return web.JSON(Envelope{Status: "success", Code: 200, Message: message, Data: data})
}

func Error(code int, err, message string) *web.Response {
	return web.JSON(Envelope{
		Status:  "error",
		Code:    code,
		Error:   &err,
		Message: message,
		Data:    []any{},
	}).WithStatus(code)
}