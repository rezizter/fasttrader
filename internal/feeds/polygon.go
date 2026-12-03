package feeds

import (
	"encoding/json"
	"fmt"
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
	Results []PolygonAgg `json:"results"`
}

func StartPolygonFeed(h *hub.Hub, symbol, apiKey string) {
	go func() {
		for {
			url := fmt.Sprintf("https://api.polygon.io/v2/aggs/ticker/%s/range/1/minute/%s/%s?apiKey=%s", symbol,
				time.Now().Add(-30*time.Minute).Format("2006-01-02"), time.Now().Format("2006-01-02"), apiKey)

			resp, err := http.Get(url)
			if err != nil {
				time.Sleep(10 * time.Second)
				continue
			}

			var pr PolygonResponse
			err = json.NewDecoder(resp.Body).Decode(&pr)
			resp.Body.Close()

			if err == nil && len(pr.Results) > 0 {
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
			}
			time.Sleep(60 * time.Second)
		}
	}()
}
