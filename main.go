package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "os"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/patrickmn/go-cache"
)

var c = cache.New(10*time.Minute, 15*time.Minute) // Cache API results

func getWeather(city string) (map[string]interface{}, error) {
    if cached, found := c.Get(city); found {
        return cached.(map[string]interface{}), nil
    }

    apiKey := os.Getenv("WEATHER_API_KEY")
    if apiKey == "" {
        return nil, fmt.Errorf("missing API key")
    }

    url := fmt.Sprintf(
        "http://api.weatherapi.com/v1/forecast.json?key=%s&q=%s&days=7&aqi=yes&alerts=no",
        apiKey, city,
    )

    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var data map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
        return nil, err
    }

    c.Set(city, data, cache.DefaultExpiration)
    return data, nil
}

func main() {
    r := gin.Default()

    r.GET("/api/weather/:city", func(ctx *gin.Context) {
        city := ctx.Param("city")
        data, err := getWeather(city)
        if err != nil {
            ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        ctx.JSON(http.StatusOK, data)
    })

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    r.Run(":" + port)
}
