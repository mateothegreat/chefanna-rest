package main

import (
	"os"

	"github.com/mateothegreat/chefanna-rest/cmd/users"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/multilog"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:          "chefanna",
	Short:        "ChefAnna administration CLI",
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		verbose, _ := cmd.Flags().GetBool("verbose")
		level := multilog.INFO
		if verbose {
			level = multilog.DEBUG
		}
		logger := multilog.NewConsoleLogger(&multilog.NewConsoleLoggerArgs{
			Level:  level,
			Format: multilog.FormatText,
		})
		multilog.RegisterLogger(multilog.LogMethod("console"), logger)

		conf.Init()
		database.Connect(conf.Config.Database.URI)
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		database.Disconnect()
	},
}

func init() {
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	rootCmd.AddCommand(users.UsersCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
