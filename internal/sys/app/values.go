package app

type ctxKey string

const KeyValues ctxKey = "values"

type Values struct {
	TraceID string
	UserID  string
}
