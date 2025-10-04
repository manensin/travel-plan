package airfare

import (
    "errors"
    "math/rand"
    "time"

    "weathertravel/internal/models"
)

// Provider is an interface for airfare providers
type Provider interface {
    GetAirfare(req models.AirfareRequest) (float64, error)
}

// MockProvider returns a pseudo-random price based on destination to simulate an API.
type MockProvider struct{}

func NewMockProvider() *MockProvider { return &MockProvider{} }

func (m *MockProvider) GetAirfare(req models.AirfareRequest) (float64, error) {
    if req.To == "" {
        return 0, errors.New("destination empty")
    }
    // seed with day to be somewhat stable
    seed := time.Now().UTC().YearDay()
    r := rand.New(rand.NewSource(int64(seed) + int64(len(req.To))))
    base := 1500.0
    // vary price by a deterministic pseudo-random amount
    delta := float64(r.Intn(5000))
    return base + delta, nil
}
