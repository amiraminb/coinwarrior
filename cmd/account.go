package cmd

import (
	"github.com/amiraminb/coinwarrior/internal/tui"
	"github.com/spf13/cobra"
)

var accountCmd = &cobra.Command{
	Use:   "account",
	Short: "Manage accounts",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return tui.RunAccountAction()
	},
}

func init() {
	accountCmd.AddCommand(&cobra.Command{
		Use:               "add [name [currency [opening-balance]]]",
		Short:             "Add an account, prompting for any missing details",
		Example:           `  coinw account add "Travel Savings" USD 250`,
		Args:              cobra.MaximumNArgs(3),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := tui.RunAccountAdd(args...)
			return err
		},
	}, &cobra.Command{
		Use:     "update [name [balance]]",
		Short:   "Record a balance for one account",
		Example: `  coinw account update "Travel Savings" 325.50`,
		Args:    cobra.MaximumNArgs(2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) != 0 {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			names, err := svc.LoadAccountNames()
			if err != nil {
				return nil, cobra.ShellCompDirectiveError
			}
			return names, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := tui.RunAccountUpdate(args...)
			return err
		},
	}, &cobra.Command{
		Use:               "update-all",
		Short:             "Record a monthly balance for each account",
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.RunAccountUpdateAll()
		},
	})
	rootCmd.AddCommand(accountCmd)
}
