package trade

import (
	"database/sql"
	"log"
	"time"

	"github.com/rezizter/fasttrader/internal/hub"
)

func StartTradeEvaluationEngine(db *sql.DB) {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		for range ticker.C {
			evaluatePendingTrades(db)
		}
	}()
}

func evaluatePendingTrades(db *sql.DB) {
	rows, err := db.Query(`SELECT id, user_id, asset, direction, amount, open_price FROM trades WHERE status = 'PENDING' AND expires_at <= NOW()`)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id, userID int
		var asset, direction string
		var amount, openPrice float64

		if err := rows.Scan(&id, &userID, &asset, &direction, &amount, &openPrice); err != nil {
			continue
		}

		pState, ok := hub.GlobalPriceStore.Get(asset)
		closePrice := openPrice
		if ok {
			closePrice = pState.Close
		}

		status := "LOST"
		payout := 0.0

		if direction == "CALL" && closePrice > openPrice {
			status = "WON"
			payout = amount * 1.85 // 85% return
		} else if direction == "PUT" && closePrice < openPrice {
			status = "WON"
			payout = amount * 1.85
		} else if closePrice == openPrice {
			status = "DRAW"
			payout = amount // Refund
		}

		// Update trade
		_, _ = db.Exec(`UPDATE trades SET close_price = ?, status = ?, payout = ? WHERE id = ?`, closePrice, status, payout, id)

		// Update user balance if won or draw
		if payout > 0 {
			_, _ = db.Exec(`UPDATE users SET balance = balance + ? WHERE id = ?`, payout, userID)
		}
		log.Printf("Evaluated trade #%d: asset=%s dir=%s open=%f close=%f status=%s payout=%f", id, asset, direction, openPrice, closePrice, status, payout)
	}
}
