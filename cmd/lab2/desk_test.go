package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"github.com/yr3kdvdv/exam-ticket-generator-go/internal/lab2"
)

func demoData(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"students.xlsx", "tickets.docx"} {
		data, err := os.ReadFile(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func resultRows(t *testing.T, path string) [][]string {
	t.Helper()
	book, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	rows, err := book.GetRows(lab2.ResultsSheet)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestIssuerRetryAndAppend(t *testing.T) {
	dir := demoData(t)
	desk := newIssuer(dir)
	if catalog := desk.catalog(); catalog.Problem != "" || len(catalog.Groups) != 3 {
		t.Fatalf("unexpected catalog: %+v", catalog)
	}
	if _, err := desk.issue("EMPTY", 0); err == nil {
		t.Fatal("empty groups cannot issue tickets")
	}
	lock := filepath.Join(dir, "~$results.xlsx")
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := desk.issue("TI-221", 0); err == nil || !strings.Contains(err.Error(), "Excel") {
		t.Fatalf("expected a useful lock error, got %v", err)
	}
	if desk.pending == nil {
		t.Fatal("a save error must retain the prepared result")
	}
	prepared := *desk.pending
	if _, err := os.Stat(desk.resultsPath); !os.IsNotExist(err) {
		t.Fatalf("a failed save created the journal: %v", err)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	first, err := desk.issue("TI-221", 0)
	if err != nil {
		t.Fatal(err)
	}
	if first.Repeated || first.Questions != desk.tickets[prepared.TicketNumber].Questions {
		t.Fatalf("retry changed the prepared ticket: %+v", first)
	}
	firstRows := resultRows(t, desk.resultsPath)
	if len(firstRows) != 2 || len(firstRows[1]) != 6 || firstRows[1][5] != "нет" {
		t.Fatalf("first result was not saved immediately: %v", firstRows)
	}
	conflict := prepared
	conflict.Repeated = true
	conflict.At = conflict.At.Add(time.Minute)
	conflict.TicketNumber = prepared.TicketNumber%2 + 1
	if err := lab2.SaveResult(desk.resultsPath, conflict); err != nil {
		t.Fatal(err)
	}
	before := resultRows(t, desk.resultsPath)
	repeat, err := desk.issue("TI-221", 0)
	if err != nil {
		t.Fatal(err)
	}
	rows := resultRows(t, desk.resultsPath)
	if repeat.Number != first.Number || !repeat.Repeated || len(rows) != 4 ||
		!slices.EqualFunc(rows[:3], before, slices.Equal[[]string]) || rows[3][5] != "да" {
		t.Fatalf("repeat did not preserve the first ticket and append to the journal: %+v %v", repeat, rows)
	}
}

func TestIssuerMissingInputs(t *testing.T) {
	desk := newIssuer(t.TempDir())
	catalog := desk.catalog()
	if !strings.Contains(catalog.Problem, "students.xlsx") || !strings.Contains(catalog.Problem, "tickets.docx") ||
		len(catalog.Groups) != 0 {
		t.Fatalf("missing file errors must be shown together: %+v", catalog)
	}
	if _, err := desk.issue("TI-221", 0); err == nil {
		t.Fatal("missing sources must block issuing")
	}
}

func TestAuroraBrowser(t *testing.T) {
	if os.Getenv("LAB2_BROWSER_TESTS") != "1" {
		t.Skip("set LAB2_BROWSER_TESTS=1 to run the Chromium workflow")
	}
	dir := demoData(t)
	desk := newIssuer(dir)
	missing := newIssuer(t.TempDir())
	const browserBridge = `
window.loadCatalog = () => fetch("catalog").then(r => r.json());
window.issueTicket = async (group, index) => {
  const response = await fetch("issue", { method: "POST", body: JSON.stringify({ group, index }) });
  const answer = await response.json();
  if (!response.ok) throw new Error(answer);
  return answer;
};`
	servePage := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, pageHTML(browserBridge))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", servePage)
	mux.HandleFunc("GET /missing/{$}", servePage)
	mux.HandleFunc("GET /catalog", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(desk.catalog())
	})
	mux.HandleFunc("GET /missing/catalog", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(missing.catalog())
	})
	mux.HandleFunc("POST /issue", func(w http.ResponseWriter, r *http.Request) {
		var choice struct {
			Group string
			Index int
		}
		if err := json.NewDecoder(r.Body).Decode(&choice); err != nil {
			http.Error(w, "invalid selection", http.StatusBadRequest)
			return
		}
		ticket, err := desk.issue(choice.Group, choice.Index)
		if err != nil {
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(err.Error())
			return
		}
		_ = json.NewEncoder(w).Encode(ticket)
	})

	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	browser := exec.CommandContext(ctx, "node", "ui/aurora.test.cjs", server.URL, dir)
	output, err := browser.CombinedOutput()
	if err != nil {
		t.Fatalf("browser workflow failed: %v\n%s", err, output)
	}
	t.Logf("%s", output)
	rows := resultRows(t, desk.resultsPath)
	if len(rows) != 3 || len(rows[1]) != 6 || len(rows[2]) != 6 ||
		rows[1][5] != "нет" || rows[2][5] != "да" || !slices.Equal(rows[1][:4], rows[2][:4]) {
		t.Fatalf("expected one issue and one repeat with the same ticket: %v", rows)
	}
}
