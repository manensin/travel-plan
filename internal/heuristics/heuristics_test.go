package heuristics

import (
    "testing"

    "weathertravel/internal/models"
)

func TestScoreWeatherRanges(t *testing.T) {
    cases := []struct {
        name string
        w    models.Weather
        min  int
        max  int
    }{
        {"ideal", models.Weather{TemperatureC: 24.0, Humidity: 45, Condition: "Sunny"}, 70, 100},
        {"hot_humid_rain", models.Weather{TemperatureC: 36.0, Humidity: 85, Condition: "Heavy Rain"}, 0, 40},
        {"cool_cloudy", models.Weather{TemperatureC: 16.0, Humidity: 55, Condition: "Cloudy"}, 40, 70},
    }

    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            score := ScoreWeather(c.w)
            if score < c.min || score > c.max {
                t.Fatalf("%s: score %d out of expected range [%d,%d]", c.name, score, c.min, c.max)
            }
        })
    }
}
