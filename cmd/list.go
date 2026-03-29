package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"task-cli/internal/auth"
	"task-cli/internal/storage"

	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list [status]",
	Short: "Display your tasks (optional filters: todo, in-progress, done)",
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		username, err := auth.GetCurrentUser()
		if err != nil {
			fmt.Println(err)
			return
		}

		tasks, err := storage.LoadTasks(username)
		if err != nil {
			fmt.Println("You have no tasks. Use 'task-cli add' to create one")
			return
		}

		filter := ""
		if len(args) == 1 {
			filter = args[0]

			if filter != "todo" && filter != "in-progress" && filter != "done" {
				fmt.Println("Error: The filter must be 'todo', 'in-progress' or 'done'")
				return
			}
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATUS\tDESCRIPTION\tCREATED")
		fmt.Fprintln(w, "--\t------\t-----------\t-------")

		count := 0
		for _, t := range tasks {
			if (filter != "" && t.Status != filter) || t.IsDeleted == true {
				continue
			}


			fecha := t.CreatedAt.Format("02-Jan-2006")

			fmt.Fprintf(w, "%d\t[%s]\t%s\t%s\n", t.ID, t.Status, t.Description, fecha)
			count++
		}

		w.Flush()


		if count == 0 && filter != "" {
			fmt.Printf("\nYou have no tasks with status '%s'.\n", filter)		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)

}
