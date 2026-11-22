package timedelay

import "time"

const (
	// пауза, чтобы сервер успел обработать предыдущий запрос
	ServerSettleDelay = 800 * time.Millisecond
)
