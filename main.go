package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"auto-checkpoint/events"
	"auto-checkpoint/monitor"
	"auto-checkpoint/scheduler"
)

func main() {
	// cli flags
	mode := flag.String("mode", "", "Mode: schedule | cpu | event")
	container := flag.String("container", "myapp", "Container name to checkpoint")
	cron := flag.String("cron", "*/2 * * * *", "Cron expression for schedule mode")
	threshold := flag.Int("threshold", 80, "CPU threshold % for cpu mode")
	event := flag.String("event", "node-drain", "event type for event loop")
	flag.Parse()

	if *mode == "" {
		fmt.Println("Error: mode is required (schedule | cpu | event)")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("\n🚀 Auto Checkpoint Simulator\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("📦 Container : %s\n", *container)
	fmt.Printf("⚙️  Mode      : %s\n", *mode)
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")

	// grace ful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	switch *mode {
	case "schedule":
		scheduler.Start(*cron, *container, quit)
	case "cpu":
		monitor.Start(*threshold, *container, quit)
	case "event":
		events.Start(*event, *container, quit)
	default:
		fmt.Printf("Unknown mode: %s\n", *mode)
		os.Exit(1)
	}
}
