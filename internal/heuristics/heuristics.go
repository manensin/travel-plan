package heuristics

import (
    "strings"

    "weathertravel/internal/models"
)

// ScoreWeather returns a score (0-100) where higher is better (more pleasant)
func ScoreWeather(w models.Weather) int {
    score := 50
    // temperature preference: 18-28C ideal
    if w.TemperatureC >= 18 && w.TemperatureC <= 28 {
        score += 30
    } else if w.TemperatureC >= 10 && w.TemperatureC <= 35 {
        score += 10
    } else {
        score -= 10
    }

    // humidity: lower is better (ideal 30-60)
    if w.Humidity >= 30 && w.Humidity <= 60 {
        score += 15
    } else if w.Humidity >= 10 && w.Humidity <= 80 {
        score += 5
    } else {
        score -= 10
    }

    // weather conditions
    c := strings.ToLower(w.Condition)
    if strings.Contains(c, "rain") || strings.Contains(c, "shower") || strings.Contains(c, "thunder") {
        score -= 25
    } else if strings.Contains(c, "cloud") {
        score -= 5
    } else if strings.Contains(c, "sun") || strings.Contains(c, "clear") {
        score += 10
    }

    if score < 0 {
        score = 0
    }
    if score > 100 {
        score = 100
    }
    return score
}

func IsPleasant(score int) bool { return score >= 60 }

// IsGoodToTravel returns true if weather score is good and airfare is within a threshold
func IsGoodToTravel(score int, airfare float64) bool {
    if score < 50 {
        return false
    }
    // simple airfare threshold: consider up to ₹7000 reasonable
    if airfare > 7000 {
        return false
    }
    return true
}
