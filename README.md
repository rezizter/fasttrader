# FastTrader (Binary Options & Multi-Asset CMS)

FastTrader is a high-performance Go-based alternative to binary options and multi-asset trading CMS platforms (inspired by platforms like BinaryOptionsCMS). It combines a robust MySQL backend, WebSocket real-time market streaming (via Polygon.io), and a dynamic charting interface supporting Candlestick, Line, Bar, and Heikin Ashi graph styles.

---

## Architecture & Project Structure

```
fasttrader/
├── cmd/fasttrader/           # Main application entrypoint
│   └── main.go
├── internal/
│   ├── config/              # Configuration loader
│   ├── db/                  # MySQL database initialization
│   ├── feeds/               # Real-time Polygon.io WebSocket/REST fetcher
│   └── hub/                 # WebSocket client hub for broadcasting ticks
├── web/
│   └── templates/           # HTML professional trading interface
├── configs/
│   └── fast.conf            # Local development configuration fallback
└── README.md
```

---

## Configuration

The application expects its configuration file to be located at **`/etc/fasttrader/fast.conf`**. 

Create the directory and configuration file:
```bash
sudo mkdir -p /etc/fasttrader
sudo vi /etc/fasttrader/fast.conf
```

Paste the following JSON structure:
```json
{
  "host": "127.0.0.1",
  "server_port": 8080,
  "listen_address": "127.0.0.1:8080",
  "db_dsn": "root:password@tcp(127.0.0.1:3306)/fasttrader?parseTime=true",
  "polygon_key": "<YOUR POLYGON KEY>",
  "currency": "ZAR"
}
```

---

## MySQL Install

1. **Install Percona**:
```bash
sudo dnf install -y https://repo.percona.com/yum/percona-release-latest.noarch.rpm
```

2. **Enable the Percona Server Repository**:
```bash
sudo percona-release setup -y ps-84-lts
```

3. **Install Percona Server for MySQL**:
```bash
sudo dnf install -y percona-server-server
```

4. **Start and Enable the Service**:
```bash
sudo systemctl enable --now mysqld
```
Verify that the service is running
```bash
sudo systemctl status mysqld
```

5. **Secure the Installation**:
```bash
sudo grep 'temporary password' /var/log/mysqld.log
```
Log into the MySQL shell using that temporary password:
```bash
mysql -u root -p
```
Once inside the MySQL prompt, set a strong permanent password:
```sql
ALTER USER 'root'@'localhost' IDENTIFIED BY 'YourStrongPassword123!';
FLUSH PRIVILEGES;
EXIT;
```

---

## Installation & Setup

1. **Clone the repository**:
   ```bash
   git clone https://github.com/rezizter/fasttrader.git
   cd fasttrader
   ```

2. **Initialize Go Modules**:
   ```bash
   go mod init github.com/rezizter/fasttrader
   go mod tidy
   ```

3. **Set up MySQL Database**:
   Log into your MySQL server and create the database:
   ```sql
   CREATE DATABASE fasttrader;
   ```

---

## Running the Platform

1. **Start the Go Application**:
   ```bash
   go run cmd/fasttrader/main.go
   ```

2. **Access the Trading Platform**:
   Open your browser and navigate to:
   `http://localhost:8080`

3. **Features Available**:
   - **Real-Time Data**: Automatically connects to Polygon.io using your token to stream live price data.
   - **Dynamic Charts**: Instantly toggle between Candlestick, Line, Bar, and Heikin Ashi graph visualizations.
   - **Binary Options Panel**: Interactive Call/Put buttons for executing options trades.
