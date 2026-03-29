package cmd

import (
	"fmt"
	"strconv"
	"task-cli/internal/auth"
	"task-cli/internal/storage"

	"github.com/spf13/cobra"
)

// markInProgressCmd represents the markInProgress command
var markInProgressCmd = &cobra.Command{
	Use:   "mark-in-progress [ID]",
	Short: "Marks a task as 'in-progress'",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		username, err := auth.GetCurrentUser()
		if err != nil {
			fmt.Println(err)
			return
		}

		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Error: ID must be a valid number")
			return
		}

		err = storage.UpdateStatus(username, id, "in-progress")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

	fmt.Printf("Task %d marked as in progress.\n", id)
	},
}

func init() {
	rootCmd.AddCommand(markInProgressCmd)

}
