package monitor

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

type CPUMetrics struct {
	Container string
	Usage     float64
	Timestamp time.Time
}

func simulateCPUUsage() float64 {
	// Simulate realistic CPU fluctuation
	// Starts normal, spikes after some time
	base := 30.0 + rand.Float64()*20.0 // 30-50%
	spike := rand.Float64()

	// 20% of spike
	if spike > 0.8 {
		return 75.0 + rand.Float64()*20.0 // 75-95%
	}
	return base
}

func simulateCheckpoint(container string, cpu float64, reason string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("🚨 [%s] THRESHOLD BREACHED — CHECKPOINT TRIGGERED\n", timestamp)
	fmt.Printf("   📦 Container  : %s\n", container)
	fmt.Printf("   🔧 Trigger    : CPU Threshold\n")
	fmt.Printf("   📊 CPU Usage  : %.2f%%\n", cpu)
	fmt.Printf("   ⚠️  Reason    : %s\n", reason)
	fmt.Printf("   💾 Action     : POST /checkpoint/%s\n", container)
	fmt.Printf("   ⏱️  Duration   : ~2.1s (simulated)\n")
	fmt.Printf("   📁 Archive    : checkpoint-%s-%s.tar\n\n",
		container,
		time.Now().Format("2006-01-02T15-04-05"),
	)
}

func Start(threshold int, container string, quit chan os.Signal) {
	fmt.Printf("📊 CPU Monitor Mode Active\n")
	fmt.Printf("   Container  : %s\n", container)
	fmt.Printf("   Threshold  : %d%%\n\n", threshold)

	// Cooldown tracking — prevent rapid consecutive checkpoints
	lastCheckpoint := time.Time{}
	cooldown := 30 * time.Second

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	fmt.Printf("🟢 Monitoring CPU... Press Ctrl+C to stop\n\n")

	for {
		select {
		case <-ticker.C:
			cpu := simulateCPUUsage()
			timestamp := time.Now().Format("15:04:05")

			// Show current CPU reading
			bar := buildProgressBar(cpu)
			fmt.Printf("📈 [%s] CPU: %s %.1f%%\n", timestamp, bar, cpu)

			// Check threshold
			if cpu >= float64(threshold) {
				// Check cooldown
				if time.Since(lastCheckpoint) < cooldown {
					remaining := cooldown - time.Since(lastCheckpoint)
					fmt.Printf("   ⏳ Cooldown active — %ds remaining\n\n",
						int(remaining.Seconds()))
					continue
				}

				fmt.Println()
				simulateCheckpoint(container, cpu,
					fmt.Sprintf("CPU exceeded %d%% threshold", threshold))
				lastCheckpoint = time.Now()
			}

		case <-quit:
			fmt.Printf("\n🛑 CPU Monitor stopped gracefully\n")
			return
		}
	}
}

func buildProgressBar(cpu float64) string {
	filled := int(cpu / 5)
	bar := "["
	for i := 0; i < filled; i++ {
		if i < filled {
			if cpu >= 80 {
				bar += "█"
			} else if cpu >= 60 {
				bar += "▓"
			} else if cpu >= 40 {
				bar += "▒"
			} else {
				bar += "░"
			}
		} else {
			bar += " "
		}
	}

	bar += "]"
	return bar
}
