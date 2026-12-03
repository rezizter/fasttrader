package feeds

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/rezizter/fasttrader/internal/hub"
)

type PolygonAgg struct {
	Timestamp int64   `json:"t"`
	Open      float64 `json:"o"`
	High      float64 `json:"h"`
	Low       float64 `json:"l"`
	Close     float64 `json:"c"`
}

type PolygonResponse struct {
	Status  string       `json:"status"`
	Results []PolygonAgg `json:"results"`
	Message string       `json:"message"`
}

// StartPolygonFeed starts fetching aggregates from Polygon.io with a given timeframe (multiplier and timespan, e.g. "1/minute", "1/hour", "1/day"), up to 23 months back.
func StartPolygonFeed(h *hub.Hub, symbol, timeframe, apiKey string) {
	if timeframe == "" {
		timeframe = "1/minute"
	}

	go func() {
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		basePrice := 1.0850
		if symbol == "C:GBPUSD" {
			basePrice = 1.2750
		} else if symbol == "X:BTCUSD" {
			basePrice = 65000.0
		}

		// Initial seed data spanning up to 23 months max
		now := time.Now().Unix() - (23 * 30 * 86400)
		for i := 0; i < 100; i++ {
			t := now + int64(i*86400)
			change := (rng.Float64() - 0.49) * (basePrice * 0.005)
			open := basePrice
			close := basePrice + change
			high := max(open, close) + rng.Float64()*(basePrice*0.002)
			low := min(open, close) - rng.Float64()*(basePrice*0.002)
			basePrice = close

			pState := hub.PriceState{
				Symbol: symbol,
				Time:   t,
				Open:   open,
				High:   high,
				Low:    low,
				Close:  close,
			}
			hub.GlobalPriceStore.Update(symbol, pState)
		}

		for {
			// Max timeframe up to 23 months ago
			fromDate := time.Now().Add(-23 * 30 * 24 * time.Hour).Format("2006-01-02")
			toDate := time.Now().Format("2006-01-02")
			url := fmt.Sprintf("https://api.polygon.io/v2/aggs/ticker/%s/range/%s/%s/%s?apiKey=%s", symbol,
				timeframe, fromDate, toDate, apiKey)

			resp, err := http.Get(url)
			fetched := false
			if err == nil {
				var pr PolygonResponse
				err = json.NewDecoder(resp.Body).Decode(&pr)
				resp.Body.Close()

				if err == nil && len(pr.Results) > 0 {
					fetched = true
					for _, agg := range pr.Results {
						pState := hub.PriceState{
							Symbol: symbol,
							Time:   agg.Timestamp / 1000,
							Open:   agg.Open,
							High:   agg.High,
							Low:    agg.Low,
							Close:  agg.Close,
						}
						hub.GlobalPriceStore.Update(symbol, pState)

						msg, _ := json.Marshal(map[string]interface{}{
							"symbol": symbol,
							"time":   pState.Time,
							"open":   pState.Open,
							"high":   pState.High,
							"low":    pState.Low,
							"close":  pState.Close,
						})
						h.Broadcast <- msg
					}
				} else {
					log.Printf("Polygon API note for %s (%s): status=%s message=%s (falling back to simulation)", symbol, timeframe, pr.Status, pr.Message)
				}
			}

			if !fetched {
				t := time.Now().Unix()
				change := (rng.Float64() - 0.49) * (basePrice * 0.0008)
				open := basePrice
				close := basePrice + change
				high := max(open, close) + rng.Float64()*(basePrice*0.0003)
				low := min(open, close) - rng.Float64()*(basePrice*0.0003)
				basePrice = close

				pState := hub.PriceState{
					Symbol: symbol,
					Time:   t,
					Open:   open,
					High:   high,
					Low:    low,
					Close:  close,
				}
				hub.GlobalPriceStore.Update(symbol, pState)

				msg, _ := json.Marshal(map[string]interface{}{
					"symbol": symbol,
					"time":   pState.Time,
					"open":   pState.Open,
					"high":   pState.High,
					"low":    pState.Low,
					"close":  pState.Close,
				})
				h.Broadcast <- msg
			}

			time.Sleep(60 * time.Second)
		}
	}()
}
