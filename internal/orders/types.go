package orders

type orderItem struct {
	ProductId    int64 `json:"productId"`
	Quantity     int32 `json:"quantity"`
	PriceInCents int64 `json:"priceInCents"`
}

type createOrderParams struct {
	CustomerID int64       `json:"customerId"`
	Items      []orderItem `json:"items"`
}
