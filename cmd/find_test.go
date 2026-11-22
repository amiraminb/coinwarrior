package cmd

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/amiraminb/coinwarrior/internal/model"
)

func runFind(t *testing.T) (string, error) {
	t.Helper()
	cmd := newRootCommand()
	cmd.SetArgs([]string{"-f"})
	var output bytes.Buffer
	cmd.SetOut(&output)
	err := cmd.Execute()
	return output.String(), err
}

func TestFindLooksUpCategoryByFuzzyNote(t *testing.T) {
	if _, err := exec.LookPath("fzf"); err != nil {
		t.Skip("fzf is not installed")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("FZF_DEFAULT_OPTS_FILE", "")
	if err := repo.SaveTransactions([]model.Transaction{
		{Date: "2024-02-03", Type: "expense", AmountMinor: 899, Currency: "CAD", Category: "Personal Care", Note: "Hair\nconditioner"},
		{Date: "2026-05-21", Category: "Groceries", Note: "Bread"},
	}); err != nil {
		t.Fatal(err)
	}
	// Use fzf's non-interactive filter to exercise the real matcher without a TTY.
	t.Setenv("FZF_DEFAULT_OPTS", "--filter=cndtnr")
	got, err := runFind(t)
	if err != nil || got != "Personal Care | Hair conditioner | 2024-02-03\n" {
		t.Fatalf("fuzzy note search: output %q, error %v", got, err)
	}
	t.Setenv("FZF_DEFAULT_OPTS", "--filter=zzzz")
	if got, err := runFind(t); err != nil || got != "" {
		t.Fatalf("unmatched search: output %q, error %v", got, err)
	}
}

func TestFindWithoutFzf(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	if got, err := runFind(t); err != nil || !strings.Contains(got, "No saved transactions") {
		t.Fatalf("empty ledger: output %q, error %v", got, err)
	}
	if err := repo.SaveTransactions([]model.Transaction{{Note: "Conditioner"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := runFind(t); err == nil || !strings.Contains(err.Error(), "install fzf") {
		t.Fatalf("missing fzf: error %v", err)
	}
}
