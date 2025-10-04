package main

import (
    "flag"
    "fmt"
    "os"
    "strings"

    "weathertravel/internal/airfare"
    "weathertravel/internal/heuristics"
    "weathertravel/internal/weather"
    "weathertravel/internal/models"
)

func usage() {
    fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s -city="+"<city1,city2,...>\n", os.Args[0])
    flag.PrintDefaults()
}

func main() {
    cityList := flag.String("city", "", "Comma-separated list of Indian cities (e.g. Mumbai,Delhi)")
    debug := flag.Bool("debug", false, "Enable debug output")
    flag.Usage = usage
    flag.Parse()

    if *cityList == "" {
        usage()
        os.Exit(1)
    }

    cities := strings.Split(*cityList, ",")

    afClient := airfare.NewMockProvider()

    for _, raw := range cities {
        city := strings.TrimSpace(raw)
        if city == "" {
            continue
        }

        w, err := weather.FetchWeather(city)
        if err != nil {
            fmt.Printf("%s: error fetching weather: %v\n", city, err)
            continue
        }

        price, err := afClient.GetAirfare(models.AirfareRequest{From: "BOM", To: w.Location, Date: "2025-10-10"})
        if err != nil {
            fmt.Printf("%s: error fetching airfare: %v\n", city, err)
            continue
        }

        score := heuristics.ScoreWeather(w)
        pleasant := heuristics.IsPleasant(score)
        travel := heuristics.IsGoodToTravel(score, price)

        fmt.Printf("City: %s\n", city)
        fmt.Printf("  Location: %s\n", w.Location)
        if *debug {
            fmt.Printf("  Raw Temp(C): %.1f  Humidity: %d%%  Condition: %s\n", w.TemperatureC, w.Humidity, w.Condition)
        } else {
            fmt.Printf("  Temp: %.1f°C  Condition: %s\n", w.TemperatureC, w.Condition)
        }
        fmt.Printf("  Pleasant: %v\n", pleasant)
        fmt.Printf("  Good to travel: %v\n", travel)
        fmt.Printf("  Current airfare (one-way): ₹%0.2f\n", price)
        fmt.Println("---")
    }
}
