package events

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

type K8sEvent struct {
	Type      string
	Reason    string
	Message   string
	Timestamp time.Time
}

func simulateCheckpoint(container string, event K8sEvent) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("🚨 [%s] K8S EVENT DETECTED — CHECKPOINT TRIGGERED\n", timestamp)
	fmt.Printf("   📦 Container  : %s\n", container)
	fmt.Printf("   🔧 Trigger    : Kubernetes Event\n")
	fmt.Printf("   📡 Event Type : %s\n", event.Type)
	fmt.Printf("   💬 Reason     : %s\n", event.Reason)
	fmt.Printf("   📝 Message    : %s\n", event.Message)
	fmt.Printf("   💾 Action     : POST /checkpoint/%s\n", container)
	fmt.Printf("   ⏱️  Duration   : ~1.8s (simulated)\n")
	fmt.Printf("   📁 Archive    : checkpoint-%s-%s.tar\n\n",
		container,
		time.Now().Format("2006-01-02T15-04-05"),
	)
}

func generateRandomEvent(eventType string) *K8sEvent {
	// 15% chance of event occurring per tick
	if rand.Float64() > 0.15 {
		return nil
	}

	events := map[string]K8sEvent{
		"node-drain": {
			Type:      "Warning",
			Reason:    "NodeDrain",
			Message:   "Node is being drained for maintenance",
			Timestamp: time.Now(),
		},
		"pod-eviction": {
			Type:      "Warning",
			Reason:    "Eviction",
			Message:   "Pod is being evicted due to resource pressure",
			Timestamp: time.Now(),
		},
		"preemption": {
			Type:      "Warning",
			Reason:    "Preempting",
			Message:   "Pod is being preempted by higher priority pod",
			Timestamp: time.Now(),
		},
		"oom": {
			Type:      "Warning",
			Reason:    "OOMKilling",
			Message:   "Container is about to be OOM killed",
			Timestamp: time.Now(),
		},
	}

	if event, ok := events[eventType]; ok {
		return &event
	}

	// Return random event if type not found
	keys := []string{"node-drain", "pod-eviction", "preemption", "oom"}
	randomKey := keys[rand.Intn(len(keys))]
	e := events[randomKey]
	return &e
}

func printWatchingStatus(container string, eventType string) {
	timestamp := time.Now().Format("15:04:05")
	fmt.Printf("👁️  [%s] Watching for %s events on container: %s\n",
		timestamp, eventType, container)
}

func Start(eventType string, container string, quit chan os.Signal) {
	fmt.Printf("🎯 Event Watcher Mode Active\n")
	fmt.Printf("   Container  : %s\n", container)
	fmt.Printf("   Event Type : %s\n\n", eventType)

	validEvents := map[string]bool{
		"node-drain":   true,
		"pod-eviction": true,
		"preemption":   true,
		"oom":          true,
		"all":          true,
	}

	if !validEvents[eventType] {
		fmt.Printf("❌ Unknown event type: %s\n", eventType)
		fmt.Printf("   Valid options: node-drain | pod-eviction | preemption | oom | all\n")
		return
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	// Track last checkpoint to prevent duplicates
	lastCheckpoint := time.Time{}
	cooldown := 10 * time.Second

	fmt.Printf("🟢 Watching K8s events... Press Ctrl+C to stop\n\n")

	for {
		select {
		case <-ticker.C:
			printWatchingStatus(container, eventType)

			// Generate simulated event
			watchType := eventType
			if eventType == "all" {
				watchType = "random"
			}

			event := generateRandomEvent(watchType)

			if event != nil {
				// Check cooldown
				if time.Since(lastCheckpoint) < cooldown {
					remaining := cooldown - time.Since(lastCheckpoint)
					fmt.Printf("   ⏳ Cooldown active — %ds remaining\n\n",
						int(remaining.Seconds()))
					continue
				}

				fmt.Println()
				simulateCheckpoint(container, *event)
				lastCheckpoint = time.Now()
			}

		case <-quit:
			fmt.Printf("\n🛑 Event Watcher stopped gracefully\n")
			return
		}
	}
}
