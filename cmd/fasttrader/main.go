package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/rezizter/fasttrader/internal/config"
	"github.com/rezizter/fasttrader/internal/db"
	"github.com/rezizter/fasttrader/internal/feeds"
	"github.com/rezizter/fasttrader/internal/handlers"
	"github.com/rezizter/fasttrader/internal/hub"
	"github.com/rezizter/fasttrader/internal/trade"
)

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func main() {
	// Load configuration from /etc/fasttrader/fast.conf (or local fallback for testing)
	cfgPath := "/etc/fasttrader/fast.conf"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		log.Printf("Warning: Could not load from %s, attempting local config...", cfgPath)
		cfg, err = config.LoadConfig("configs/fast.conf")
		if err != nil {
			log.Fatalf("Failed to load configuration: %v", err)
		}
	}

	// Initialize MySQL Database
	database := db.InitDB(cfg.DBDSN)
	defer database.Close()

	// Initialize WebSocket Hub
	h := hub.NewHub()
	go h.Run()

	// Start Live Market Feed from Polygon.io for multiple symbols with 23-month max timeframe support
	feeds.StartPolygonFeed(h, "C:EURUSD", "1/minute", cfg.PolygonKey)
	feeds.StartPolygonFeed(h, "C:GBPUSD", "1/minute", cfg.PolygonKey)
	feeds.StartPolygonFeed(h, "X:BTCUSD", "1/minute", cfg.PolygonKey)

	// Start Trade Expiration & Payout Evaluation Engine
	trade.StartTradeEvaluationEngine(database)

	// Setup Handlers & Web Server
	hd := handlers.NewHandlers(database)

	r := gin.Default()
	r.LoadHTMLGlob("web/templates/*")

	// Frontend Views
	r.GET("/", hd.GetIndex)
	r.GET("/login", hd.GetLogin)
	r.GET("/register", hd.GetRegister)
	r.GET("/dashboard", hd.GetDashboard)
	r.GET("/admin", hd.GetAdmin)

	r.POST("/login", hd.PostLogin)
	r.POST("/register", hd.PostRegister)

	// API Endpoints
	r.GET("/api/user", hd.GetUserAPI)
	r.GET("/api/assets", hd.GetAssetsAPI)
	r.GET("/api/history", hd.GetHistoryAPI)
	r.POST("/api/trade", hd.PostTradeAPI)
	r.GET("/api/trades", hd.GetTradesAPI)
	r.GET("/api/admin/stats", hd.GetAdminStatsAPI)

	// WebSocket Streaming endpoint
	r.GET("/ws", func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Print("upgrade error:", err)
			return
		}
		h.Register(conn)
	})

	addr := cfg.ListenAddress
	if addr == "" {
		addr = fmt.Sprintf("%s:%d", cfg.Host, cfg.ServerPort)
	}
	log.Printf("Starting FastTrader server on %s", addr)
	r.Run(addr)
}
