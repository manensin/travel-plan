package models

// Weather holds simplified weather information
type Weather struct {
    Location     string
    TemperatureC float64
    Humidity     int
    Condition    string
}

// AirfareRequest contains parameters for airfare lookup
type AirfareRequest struct {
    From string
    To   string
    Date string // YYYY-MM-DD
}
