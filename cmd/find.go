package cmd

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"unicode"

	"github.com/amiraminb/coinwarrior/internal/model"
	"github.com/amiraminb/coinwarrior/internal/tui"
	"github.com/spf13/cobra"
)

func findTransactions(cmd *cobra.Command) error {
	transactions, err := repo.LoadTransactions()
	if err != nil {
		return err
	}
	if len(transactions) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No saved transactions to search.")
		return nil
	}

	tui.SortTransactionsByDateDesc(transactions)
	var rows strings.Builder
	for _, tx := range transactions {
		rows.WriteString(transactionSearchRow(tx))
		rows.WriteByte('\n')
	}

	fzf := exec.CommandContext(cmd.Context(), "fzf", "--layout=reverse", "--prompt=Find transaction> ", "--header=Category | Note | Date")
	fzf.Stdin = strings.NewReader(rows.String())
	fzf.Stdout = cmd.OutOrStdout()
	fzf.Stderr = cmd.ErrOrStderr()
	if err := fzf.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("install fzf and make sure it is on your PATH to use coinw -f")
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == 130) {
			return nil // No match or the user cancelled.
		}
		return fmt.Errorf("fzf: %w", err)
	}
	return nil
}

func transactionSearchRow(tx model.Transaction) string {
	category := tx.Category
	if category == "" {
		category = "(no category)"
	}
	row := fmt.Sprintf("%s | %s | %s", category, tx.Note, tx.Date)
	// fzf expects one line per candidate, even when an imported note spans lines.
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, row)
}
