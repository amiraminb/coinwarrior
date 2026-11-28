package cmd

import (
	"strings"
	"testing"
	"time"

	"github.com/amiraminb/coinwarrior/internal/model"
)

func TestAccountReportShowsEveryRecordedBalanceByLocalMonth(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	record := func(month time.Month, day int, cents int64) model.BalanceRecord {
		// In UTC the October record would incorrectly fall in November.
		at := time.Date(2026, month, day, 23, 45, 0, 0, time.FixedZone("PDT", -7*60*60))
		return model.BalanceRecord{RecordedAt: at, BalanceMinor: cents}
	}
	if err := repo.SaveAccounts([]model.Account{
		{Name: "Checking", Currency: "CAD", BalanceMinor: 9900, BalanceHistory: []model.BalanceRecord{
			record(10, 31, 8800), record(11, 2, 10100), record(11, 28, 10000),
		}},
		{Name: "Savings", Currency: "USD", BalanceMinor: 45000, BalanceHistory: []model.BalanceRecord{
			record(11, 2, 40000),
		}},
		{Name: "Legacy", Currency: "CAD", BalanceMinor: 500},
	}); err != nil {
		t.Fatal(err)
	}
	output := captureBudgetOutput(t, runAccountReport)
	current, history, ok := strings.Cut(output, "Monthly Balance History")
	if !ok || !strings.Contains(current, "99.00") || !strings.Contains(current, "104.00") {
		t.Fatalf("missing current balance, CAD total, or history:\n%s", output)
	}
	// Normalize table padding so each assertion checks an entire historical row.
	history = strings.Join(strings.Fields(history), " ")
	for _, want := range []string{
		"2026-11", "2026-11-28 23:45:00 Checking CAD 100.00",
		"2026-11-02 23:45:00 Checking CAD 101.00", "2026-11-02 23:45:00 Savings USD 400.00",
		"2026-10", "2026-10-31 23:45:00 Checking CAD 88.00",
	} {
		_, rest, found := strings.Cut(history, want)
		if !found {
			t.Fatalf("missing or out-of-order %q:\n%s", want, output)
		}
		history = rest
	}
	if strings.Count(output, "Legacy") != 1 {
		t.Fatalf("legacy account should only appear in current balances:\n%s", output)
	}
}
