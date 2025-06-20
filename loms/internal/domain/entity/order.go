package entity

type (
	ID  int64
	Sku int64
)

type Order struct {
	OrderID ID
	Status  string
	UserID  ID
	Items   []OrderItem
}

type OrderItem struct {
	ID    Sku
	Count uint32
}
