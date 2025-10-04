# WeatherTravel CLI

Small Go CLI that fetches weather for Indian cities and gives simple advice whether the weather is pleasant and if it's good to travel. It also returns a mock airfare price.

Build

Run from the repository root (requires Go 1.20+):

```bash
go build -o bin/weathertravel ./cmd/weathertravel
```

Usage

```bash
./bin/weathertravel -city="Mumbai,Delhi"         # default
./bin/weathertravel -city="Bengaluru" -debug     # debug output
```

What it does

- Uses wttr.in JSON API to fetch current weather.
- Uses simple heuristics to score pleasantness.
- Uses a mock airfare provider to return a pseudo-random one-way price in INR. Need to be replaced with a service provider with actual airfare and best flight cost .

