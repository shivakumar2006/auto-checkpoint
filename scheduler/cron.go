package scheduler

import (
	"fmt"
	"os"
	"time"

	"github.com/robfig/cron/v3"
)

func simulateCheckpoint(container string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("✅ [%s] CHECKPOINT TRIGGERED\n", timestamp)
	fmt.Printf("   📦 Container  : %s\n", container)
	fmt.Printf("   🔧 Trigger    : Scheduled (cron)\n")
	fmt.Printf("   💾 Action     : POST /checkpoint/%s\n", container)
	fmt.Printf("   ⏱️  Duration   : ~2.3s (simulated)\n")
	fmt.Printf("   📁 Archive    : checkpoint-%s-%s.tar\n\n",
		container,
		time.Now().Format("2006-01-02T15-04-05"),
	)
}

func Start(cronExp string, container string, quit chan os.Signal) {
	fmt.Printf("⏰ Schedule Mode Active\n")
	fmt.Printf("   Cron Expression : %s\n", cronExp)
	fmt.Printf("   Container       : %s\n\n", container)

	c := cron.New()

	_, err := c.AddFunc(cronExp, func() {
		simulateCheckpoint(container)
	})

	if err != nil {
		fmt.Printf("❌ Invalid cron expression: %s\n", cronExp)
		fmt.Printf("   Example: \"*/2 * * * *\" = every 2 minutes\n")
		return
	}

	c.Start()
	fmt.Printf("🟢 Scheduler running... Press Ctrl+C to stop\n\n")

	<-quit
	fmt.Printf("\n🛑 Scheduler stopped gracefully\n")
	c.Stop()
}
