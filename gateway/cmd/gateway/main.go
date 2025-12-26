package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var (
	db            *pgxpool.Pool
	httpClient    = &http.Client{Timeout: 10 * time.Second}
	processingURL string
	debugHMAC     bool
)

/* ================= DB MODELS ================= */

type Client struct {
	ID          int
	APIKey      string
	APISecret   string
	Status      string
	RateLimitMS int
}

/* ================= INIT ================= */

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing env: %s", key)
	}
	return v
}

func initDB() {
	dsn := mustEnv("DB_DSN")
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal(err)
	}
	db = pool
}

/* ================= CLIENT LOOKUP ================= */

func loadClient(apiKey string) (*Client, error) {
	row := db.QueryRow(context.Background(),
		`SELECT id, api_key, api_secret, status, rate_limit_ms
		 FROM clients WHERE api_key=$1`, apiKey)

	c := &Client{}
	err := row.Scan(&c.ID, &c.APIKey, &c.APISecret, &c.Status, &c.RateLimitMS)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func isRouteAllowed(clientID int, path, method string) bool {
	row := db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM client_routes
		 WHERE client_id=$1 AND route=$2 AND method=$3`,
		clientID, path, method)

	var count int
	_ = row.Scan(&count)
	return count > 0
}

/* ================= HMAC ================= */

func verifyHMAC(r *http.Request, secret string) bool {
	ts := r.Header.Get("X-TIMESTAMP")
	sign := r.Header.Get("X-SIGNATURE")
	if ts == "" || sign == "" {
		return false
	}

	timestamp, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return false
	}

	now := time.Now().Unix()
	if timestamp > now+300 || timestamp < now-300 {
		return false
	}

	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts))
	mac.Write(body)

	expected := hex.EncodeToString(mac.Sum(nil))

	if debugHMAC {
		log.Println("HMAC EXPECTED:", expected)
		log.Println("HMAC RECEIVED:", sign)
	}

	return hmac.Equal([]byte(expected), []byte(sign))
}

/* ================= AUDIT ================= */

func audit(clientID int, apiKey, method, path string, code int, msg string) {
	_, _ = db.Exec(context.Background(),
		`INSERT INTO gateway_audit_logs
		 (client_id, api_key, method, path, status_code, message)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		clientID, apiKey, method, path, code, msg)
}

/* ================= HANDLER ================= */

func gatewayHandler(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-KEY")
	if apiKey == "" {
		http.Error(w, "missing api key", 401)
		return
	}

	client, err := loadClient(apiKey)
	if err != nil || client.Status != "active" {
		http.Error(w, "client blocked", 403)
		return
	}

	if !isRouteAllowed(client.ID, r.URL.Path, r.Method) {
		http.Error(w, "route not allowed", 403)
		return
	}

	if !verifyHMAC(r, client.APISecret) {
		http.Error(w, "invalid signature", 401)
		return
	}

	target := processingURL + "/internal/payment"
	req, err := http.NewRequest(r.Method, target, r.Body)
	if err != nil {
		http.Error(w, "gateway error", 500)
		return
	}
	req.Header = r.Header

	resp, err := httpClient.Do(req)
	if err != nil {
		http.Error(w, "backend error", 502)
		return
	}
	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

/* ================= MAIN ================= */

func main() {
	_ = godotenv.Load()

	processingURL = mustEnv("PROCESSING_URL")
	debugHMAC = os.Getenv("DEBUG_HMAC") == "1"

	initDB()

	http.HandleFunc("/api/v1/payment", gatewayHandler)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	log.Println("Gateway running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
