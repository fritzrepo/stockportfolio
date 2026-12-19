package comdirect

type OrderBookEntry struct {
	DepotId             string    `json:"depotId"`
	SettlementAccountId string    `json:"settlementAccountId"`
	OrderId             string    `json:"orderId"`
	CreationTimestamp   string    `json:"creationTimestamp"`
	LegNumber           int       `json:"legNumber"`
	BestEx              bool      `json:"bestEx"`
	OrderType           string    `json:"orderType"`
	OrderStatus         string    `json:"orderStatus"`
	Side                string    `json:"side"`         // "BUY" or "SELL"
	InstrumentId        string    `json:"instrumentId"` //wkn, vielleicht auch isin, je nachdem, was die API akzeptiert.
	VenueId             string    `json:"venueId"`      // Handelsplatz, z.B. "XETRA"
	Quantity            ValueUnit `json:"quantity"`
	OpenQuantity        ValueUnit `json:"openQuantity"`
	Limit               ValueUnit `json:"limit"`
	ValidityType        string    `json:"validityType"`
	ReferenceOrderId    string    `json:"referenceOrderId,omitempty"`
	Executions          []any     `json:"executions,omitempty"`
	Modifiable          bool      `json:"modifiable"`
	Deletable           bool      `json:"deletable"`
	GenerationType      string    `json:"generationType"`
}

type OrderBookResponse struct {
	Paging Paging           `json:"paging"`
	Values []OrderBookEntry `json:"values"`
}
