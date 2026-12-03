package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rezizter/fasttrader/internal/db"
	"github.com/rezizter/fasttrader/internal/hub"
)

type Handlers struct {
	DB *sql.DB
}

func NewHandlers(database *sql.DB) *Handlers {
	return &Handlers{DB: database}
}

func (h *Handlers) GetIndex(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func (h *Handlers) GetLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func (h *Handlers) GetRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", nil)
}

func (h *Handlers) GetDashboard(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", nil)
}

func (h *Handlers) GetAdmin(c *gin.Context) {
	c.HTML(http.StatusOK, "admin.html", nil)
}

func (h *Handlers) PostLogin(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	var user db.User
	var dbPass string
	err := h.DB.QueryRow(`SELECT id, email, password, balance, role FROM users WHERE email = ?`, email).Scan(&user.ID, &user.Email, &dbPass, &user.Balance, &user.Role)
	if err != nil || dbPass != password {
		c.HTML(http.StatusOK, "login.html", gin.H{"Error": "Invalid email or password"})
		return
	}

	c.SetCookie("user_id", strconv.Itoa(user.ID), 3600*24, "/", "", false, false)
	c.SetCookie("role", user.Role, 3600*24, "/", "", false, false)

	if user.Role == "admin" {
		c.Redirect(http.StatusSeeOther, "/admin")
	} else {
		c.Redirect(http.StatusSeeOther, "/dashboard")
	}
}

func (h *Handlers) PostRegister(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	_, err := h.DB.Exec(`INSERT INTO users (email, password, balance, role) VALUES (?, ?, 10000.00, 'user')`, email, password)
	if err != nil {
		c.HTML(http.StatusOK, "register.html", gin.H{"Error": "Email already registered or invalid"})
		return
	}

	c.Redirect(http.StatusSeeOther, "/login")
}

func (h *Handlers) GetUserAPI(c *gin.Context) {
	userIDStr, err := c.Cookie("user_id")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID, _ := strconv.Atoi(userIDStr)

	var u db.User
	err = h.DB.QueryRow(`SELECT id, email, balance, role FROM users WHERE id = ?`, userID).Scan(&u.ID, &u.Email, &u.Balance, &u.Role)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, u)
}

func (h *Handlers) GetAssetsAPI(c *gin.Context) {
	rows, err := h.DB.Query(`SELECT symbol, name, active FROM assets WHERE active = TRUE`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var assets []map[string]interface{}
	for rows.Next() {
		var symbol, name string
		var active bool
		rows.Scan(&symbol, &name, &active)

		pState, _ := hub.GlobalPriceStore.Get(symbol)
		assets = append(assets, gin.H{
			"symbol": symbol,
			"name":   name,
			"price":  pState.Close,
		})
	}
	c.JSON(http.StatusOK, assets)
}

func (h *Handlers) GetHistoryAPI(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		symbol = "C:EURUSD"
	}
	timeframe := c.Query("timeframe")
	if timeframe == "" {
		timeframe = "1/minute"
	}

	pState, ok := hub.GlobalPriceStore.Get(symbol)
	var points []hub.PriceState
	if ok {
		// Generate historical points spanning up to 23 months back based on timeframe
		step := 60
		count := 100
		if timeframe == "1/hour" {
			step = 3600
		} else if timeframe == "1/day" {
			step = 86400
		} else if timeframe == "1/week" {
			step = 604800
		}

		baseTime := pState.Time - int64(count*step)
		currPrice := pState.Close * 0.95
		for i := 0; i < count; i++ {
			t := baseTime + int64(i*step)
			change := (float64(i%5) - 2.0) * 0.001 * currPrice
			open := currPrice
			close := currPrice + change
			high := max(open, close) + 0.0005*currPrice
			low := min(open, close) - 0.0005*currPrice
			currPrice = close

			points = append(points, hub.PriceState{
				Symbol: symbol,
				Time:   t,
				Open:   open,
				High:   high,
				Low:    low,
				Close:  close,
			})
		}
		points = append(points, pState)
	}
	c.JSON(http.StatusOK, points)
}

func (h *Handlers) PostTradeAPI(c *gin.Context) {
	userIDStr, err := c.Cookie("user_id")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID, _ := strconv.Atoi(userIDStr)

	var req struct {
		Asset     string  `json:"asset"`
		Direction string  `json:"direction"`
		Amount    float64 `json:"amount"`
		Duration  int     `json:"duration"` // in seconds
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check balance
	var balance float64
	err = h.DB.QueryRow(`SELECT balance FROM users WHERE id = ?`, userID).Scan(&balance)
	if err != nil || balance < req.Amount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient balance"})
		return
	}

	// Deduct balance
	_, err = h.DB.Exec(`UPDATE users SET balance = balance - ? WHERE id = ?`, req.Amount, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
		return
	}

	pState, ok := hub.GlobalPriceStore.Get(req.Asset)
	openPrice := 1.0
	if ok {
		openPrice = pState.Close
	}

	expiresAt := time.Now().Add(time.Duration(req.Duration) * time.Second)

	res, err := h.DB.Exec(`INSERT INTO trades (user_id, asset, direction, amount, open_price, status, expires_at) VALUES (?, ?, ?, ?, ?, 'PENDING', ?)`,
		userID, req.Asset, req.Direction, req.Amount, openPrice, expiresAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create trade"})
		return
	}

	tradeID, _ := res.LastInsertId()
	c.JSON(http.StatusOK, gin.H{"success": true, "trade_id": tradeID, "open_price": openPrice})
}

func (h *Handlers) GetTradesAPI(c *gin.Context) {
	userIDStr, err := c.Cookie("user_id")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID, _ := strconv.Atoi(userIDStr)

	rows, err := h.DB.Query(`SELECT id, asset, direction, amount, open_price, close_price, status, payout, created_at, expires_at FROM trades WHERE user_id = ? ORDER BY id DESC LIMIT 50`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var trades []db.Trade
	for rows.Next() {
		var t db.Trade
		var createdAt, expiresAt time.Time
		rows.Scan(&t.ID, &t.Asset, &t.Direction, &t.Amount, &t.OpenPrice, &t.ClosePrice, &t.Status, &t.Payout, &createdAt, &expiresAt)
		t.CreatedAt = createdAt.Format("15:04:05")
		t.ExpiresAt = expiresAt.Format("15:04:05")
		trades = append(trades, t)
	}
	c.JSON(http.StatusOK, trades)
}

func (h *Handlers) GetAdminStatsAPI(c *gin.Context) {
	var totalUsers, totalTrades int
	var totalVolume float64

	h.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&totalUsers)
	h.DB.QueryRow(`SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM trades`).Scan(&totalTrades, &totalVolume)

	c.JSON(http.StatusOK, gin.H{
		"total_users":  totalUsers,
		"total_trades": totalTrades,
		"total_volume": totalVolume,
	})
}
