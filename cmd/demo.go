package cmd

import (
	"fmt"
	"os"
	
	"github.com/spf13/cobra"
)

var demoLogContent = `2023-10-27 10:00:01 INFO  [main] Service initialized.
2023-10-27 10:00:02 INFO  [http] Listening on port 8080.
2023-10-27 10:05:00 WARN  [db] Connection pool usage at 85%.
2023-10-27 10:15:23 ERROR [payment] Transaction failed: 504 Gateway Timeout
	at com.example.payment.Service.charge(Service.java:123)
	at com.example.api.Controller.handle(Controller.java:45)
2023-10-27 10:15:24 ERROR [payment] Retrying transaction...
2023-10-27 10:15:25 ERROR [payment] Transaction failed again. Aborting.
2023-10-27 10:16:00 INFO  [metrics] Stat flush completed.
`

var demoCmd = &cobra.Command{
	Use:   "demo",
	Short: "Run a demo scenario",
	Run: func(cmd *cobra.Command, args []string) {
		// Write sample file
		f, err := os.CreateTemp("", "logsherlock-demo-*.log")
		if err != nil {
			fmt.Println("Error creating temp file:", err)
			return
		}
		defer os.Remove(f.Name())
		
		if _, err := f.WriteString(demoLogContent); err != nil {
			fmt.Println("Error writing demo logs:", err)
			return
		}
		f.Close()
		
		fmt.Printf("Running demo on %s...\n", f.Name())
		fmt.Println("---------------------------------------------------")
		

		// Run Triage manually
        // We act as if 'triage' was called with the file
        triageCmd.Run(triageCmd, []string{f.Name()})
		
		fmt.Println("\nTo run analysis analysis with AI, try:")
		fmt.Printf("logsherlock analyze %s\n", f.Name())
	},
}

func init() {
	rootCmd.AddCommand(demoCmd)
}
