package weather

import (
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "time"

    "weathertravel/internal/models"
)

// FetchWeather fetches simple weather info for a city using wttr.in's JSON API.
func FetchWeather(city string) (models.Weather, error) {
    var w models.Weather
    base := "https://wttr.in/"
    q := url.PathEscape(city) + "?format=j1"
    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Get(base + q)
    if err != nil {
        return w, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != 200 {
        return w, fmt.Errorf("unexpected status: %s", resp.Status)
    }

    var raw map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
        return w, err
    }

    // Parse a few fields safely
    if nearestArea, ok := raw["nearest_area"].([]interface{}); ok && len(nearestArea) > 0 {
        if na0, ok := nearestArea[0].(map[string]interface{}); ok {
            if areaNameArr, ok := na0["areaName"].([]interface{}); ok && len(areaNameArr) > 0 {
                if an0, ok := areaNameArr[0].(map[string]interface{}); ok {
                    if val, ok := an0["value"].(string); ok {
                        w.Location = val
                    }
                }
            }
        }
    }

    if currentCondition, ok := raw["current_condition"].([]interface{}); ok && len(currentCondition) > 0 {
        if cc0, ok := currentCondition[0].(map[string]interface{}); ok {
            if tempC, ok := cc0["temp_C"].(string); ok {
                fmt.Sscanf(tempC, "%f", &w.TemperatureC)
            }
            if humidity, ok := cc0["humidity"].(string); ok {
                var h int
                fmt.Sscanf(humidity, "%d", &h)
                w.Humidity = h
            }
            if weatherDesc, ok := cc0["weatherDesc"].([]interface{}); ok && len(weatherDesc) > 0 {
                if d0, ok := weatherDesc[0].(map[string]interface{}); ok {
                    if v, ok := d0["value"].(string); ok {
                        w.Condition = v
                    }
                }
            }
        }
    }

    return w, nil
}
