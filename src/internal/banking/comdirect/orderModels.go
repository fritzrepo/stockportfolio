package comdirect

type OrderBody struct {
	DepotId      string    `json:"depotId"`
	Side         string    `json:"side"`         // "BUY" or "SELL"
	InstrumentId string    `json:"instrumentId"` //wkn, vielleicht auch isin, je nachdem, was die API akzeptiert.
	OrderType    string    `json:"orderType"`
	Quantity     ValueUnit `json:"quantity"`
	VenueId      string    `json:"venueId"` // Handelsplatz, z.B. "XETRA"
	Limit        ValueUnit `json:"limit"`
	ValidityType string    `json:"validityType"`
	Validity     string    `json:"validity,omitempty"` // Optional, nur bei bestimmten ValidityTypes erforderlich. "20YY-MM-DD"s
}

// Nicht alle Felder werden hier abgebildet, nur die für die Orderaufgabe relevanten.
// Vielleicht können wir sogar die Venue-Struktur aus der DepotTransactions-Abfrage wiederverwenden, da die relevanten Felder enthalten sind.
type OrderVenueDetail struct {
	VenueId       string   `json:"venueId"`
	Name          string   `json:"name"`
	Country       string   `json:"country"`
	Type          string   `json:"type"`
	Currencies    []string `json:"currencies"`
	Sides         []string `json:"sides"`
	ValidityTypes []string `json:"validityTypes"`
}

type OrderVenue struct {
	Venues          []OrderVenueDetail `json:"venues"`
	SellableAmounts string             `json:"sellableAmounts"`
}

type VenuesResponse struct {
	Paging Paging       `json:"paging"`
	Values []OrderVenue `json:"values"`
}

type OrderValidationResponse struct {
	DepotId       string    `json:"depotId"`
	OrderType     string    `json:"orderType"`
	Side          string    `json:"side"`
	InstrumentId  string    `json:"instrumentId"`
	VenueId       string    `json:"venueId"`
	Quantity      ValueUnit `json:"quantity"`
	Limit         ValueUnit `json:"limit"`
	ValidityType  string    `json:"validityType"`
	ExpectedValue ValueUnit `json:"expectedValue"`
}
