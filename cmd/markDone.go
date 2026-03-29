package cmd

import (
	"fmt"
	"strconv"
	"task-cli/internal/auth"
	"task-cli/internal/storage"

	"github.com/spf13/cobra"
)

// markDoneCmd represents the markDone command
var markDoneCmd = &cobra.Command{
	Use:   "mark-done [ID]",
	Short: "Marks a task as 'done'",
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

		err = storage.UpdateStatus(username, id, "done")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

	fmt.Printf("Task %d completed.\n", id)
	},
}

func init() {
	rootCmd.AddCommand(markDoneCmd)

}
