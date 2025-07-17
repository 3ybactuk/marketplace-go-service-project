package outbox

import "route256/loms/internal/domain/entity"

type Event struct {
	ID      int64
	OrderID entity.ID
	Topic   string
	Key     string
	Payload []byte
}
