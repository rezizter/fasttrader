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
	"github.com/rezizter/fasttrader/internal/hub"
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

	// Start Live Market Feed from Polygon.io
	feeds.StartPolygonFeed(h, "C:EURUSD", cfg.PolygonKey)

	// Setup Web Server
	r := gin.Default()
	r.LoadHTMLGlob("web/templates/*")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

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
