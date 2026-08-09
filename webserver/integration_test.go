//go:build integration

package webserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/amritraaz909/url-shortener-linkanalytics/core"
	"github.com/amritraaz909/url-shortener-linkanalytics/db"
	"github.com/amritraaz909/url-shortener-linkanalytics/types"
	"github.com/amritraaz909/url-shortener-linkanalytics/webserver/handlers"
	"github.com/gin-gonic/gin"
)

// setupIntegration wires the full stack (db -> core -> handlers -> gin
// routes) against a real Postgres instance and truncates the table so each
// test starts clean. Skips if TEST_DATABASE_URL isn't set -- run via
// `make test-integration`, which provisions a throwaway container.
func setupIntegration(t *testing.T) (*gin.Engine, *db.DbParams) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; run `make test-integration` to run this suite")
	}

	ctx := context.Background()
	dbOps, err := db.NewDb(ctx, dsn)
	if err != nil {
		t.Fatalf("db.NewDb: %v", err)
	}
	dbParams := dbOps.(*db.DbParams)

	if _, err := dbParams.Pool.Exec(ctx, "TRUNCATE urls"); err != nil {
		t.Fatalf("truncate urls: %v", err)
	}
	t.Cleanup(func() {
		dbParams.Pool.Exec(context.Background(), "TRUNCATE urls")
		dbParams.Close()
	})

	coreOps := core.NewCore(dbOps)
	h := handlers.NewURLHandler(coreOps, "http://localhost:8080")

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	registerRoutes(engine, h)

	return engine, dbParams
}

// shorten and redirect take no *testing.T so they're safe to call from
// goroutines (t.Fatalf from a non-test goroutine is not allowed).

func shorten(engine *gin.Engine, body string) (*httptest.ResponseRecorder, types.ShortenResponse) {
	req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	var resp types.ShortenResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp) // error-response bodies just decode to zero value
	return w, resp
}

func redirect(engine *gin.Engine, code string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/"+code, nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	return w
}

func TestIntegration_ShortenAndRedirect_RoundTrip(t *testing.T) {
	engine, _ := setupIntegration(t)

	w, resp := shorten(engine, `{"url":"https://example.com/paytm/interview"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("shorten: status = %d, want 201, body=%s", w.Code, w.Body.String())
	}
	if resp.Code == "" {
		t.Fatalf("shorten: response has empty code")
	}

	w2 := redirect(engine, resp.Code)
	if w2.Code != http.StatusMovedPermanently {
		t.Fatalf("redirect: status = %d, want 301", w2.Code)
	}
	if got := w2.Header().Get("Location"); got != "https://example.com/paytm/interview" {
		t.Fatalf("redirect: Location = %q, want original URL", got)
	}
}

func TestIntegration_ShortenIdempotent_SameURLReturnsSameCode(t *testing.T) {
	engine, _ := setupIntegration(t)

	_, first := shorten(engine, `{"url":"https://example.com/dup"}`)
	w2, second := shorten(engine, `{"url":"https://example.com/dup"}`)

	if w2.Code != http.StatusOK {
		t.Fatalf("second shorten: status = %d, want 200 (idempotent)", w2.Code)
	}
	if first.Code != second.Code {
		t.Fatalf("codes differ: first=%q second=%q, want same code for same URL", first.Code, second.Code)
	}
}

func TestIntegration_CustomAlias_CreatesAndConflicts(t *testing.T) {
	engine, _ := setupIntegration(t)

	w, resp := shorten(engine, `{"url":"https://example.com/a","alias":"paytm-analytics"}`)
	if w.Code != http.StatusCreated || resp.Code != "paytm-analytics" {
		t.Fatalf("create alias: status=%d code=%q, want 201/paytm-analytics", w.Code, resp.Code)
	}

	w2, _ := shorten(engine, `{"url":"https://example.com/b","alias":"paytm-analytics"}`)
	if w2.Code != http.StatusConflict {
		t.Fatalf("alias conflict: status = %d, want 409", w2.Code)
	}
}

func TestIntegration_RedirectUnknownCode_Returns404(t *testing.T) {
	engine, _ := setupIntegration(t)

	w := redirect(engine, "does-not-exist")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestIntegration_HitCountIncrementsOnRedirect(t *testing.T) {
	engine, dbParams := setupIntegration(t)

	_, resp := shorten(engine, `{"url":"https://example.com/hits"}`)

	const hits = 5
	for i := 0; i < hits; i++ {
		w := redirect(engine, resp.Code)
		if w.Code != http.StatusMovedPermanently {
			t.Fatalf("redirect %d: status = %d, want 301", i, w.Code)
		}
	}

	var hitCount int64
	err := dbParams.Pool.QueryRow(context.Background(),
		"SELECT hit_count FROM urls WHERE code = $1", resp.Code).Scan(&hitCount)
	if err != nil {
		t.Fatalf("query hit_count: %v", err)
	}
	if hitCount != hits {
		t.Fatalf("hit_count = %d, want %d", hitCount, hits)
	}
}

// TestIntegration_ConcurrentShorten_SameURL_NoDuplicateRows exercises the
// race the partial unique index + ON CONFLICT DO NOTHING fallback in
// db/url_db.go InsertAuto exist to close: many goroutines racing to shorten
// the same URL for the first time must all converge on exactly one row and
// one code, never create duplicates.
func TestIntegration_ConcurrentShorten_SameURL_NoDuplicateRows(t *testing.T) {
	engine, dbParams := setupIntegration(t)

	const workers = 25
	var wg sync.WaitGroup
	codes := make([]string, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, resp := shorten(engine, `{"url":"https://example.com/race"}`)
			codes[i] = resp.Code
		}(i)
	}
	wg.Wait()

	first := codes[0]
	for i, c := range codes {
		if c == "" {
			t.Fatalf("worker %d got empty code", i)
		}
		if c != first {
			t.Fatalf("worker %d code = %q, want %q (all workers must converge on one code)", i, c, first)
		}
	}

	var rowCount int
	err := dbParams.Pool.QueryRow(context.Background(),
		"SELECT count(*) FROM urls WHERE original_url = $1", "https://example.com/race").Scan(&rowCount)
	if err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("row count = %d, want exactly 1 despite %d concurrent requests", rowCount, workers)
	}
}
