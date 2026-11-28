package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/amiraminb/coinwarrior/internal/repository"
	"github.com/amiraminb/coinwarrior/internal/service"
	"github.com/amiraminb/coinwarrior/internal/tui"
	"github.com/spf13/cobra"
)

var (
	repo repository.Repository = repository.NewFileRepository()
	svc                        = service.New(repo)
)

func init() {
	tui.Svc = svc
	tui.Repo = repo
}

var version = "dev"

var rootCmd = newRootCommand()

func newRootCommand() *cobra.Command {
	var find bool
	cmd := &cobra.Command{
		Use:     "coinw",
		Short:   "Coinwarrior CLI",
		Version: version,
		// main already prints the error, so silence cobra's duplicate error line; also
		// suppress the usage dump on failure so the message isn't buried in a help wall
		// (users reach usage via --help).
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if find {
				return findTransactions(cmd)
			}
			return cmd.Help()
		},
	}
	cmd.Flags().BoolVarP(&find, "find", "f", false, "Fuzzy-search saved transactions with fzf")
	return cmd
}

func Execute() error {
	// Shell startup and Tab presses shouldn't scan the ledger or print reminders.
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
			return rootCmd.Execute()
		}
	}
	// Check before Cobra dispatch so help and other commands also get the reminder.
	now := time.Now()
	pending, err := svc.PendingRecurringTransactionCount(now)
	if err != nil {
		fmt.Fprintf(rootCmd.ErrOrStderr(), "Warning: could not check recurring transactions: %v\n", err)
	} else if pending > 0 {
		fmt.Fprintf(rootCmd.ErrOrStderr(), "Warning: %d recurring transaction(s) have not been generated through %s. Run 'coinw recurring generate'.\n", pending, now.Format("2006-01"))
	}
	return rootCmd.Execute()
}
