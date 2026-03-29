# Auto Checkpoint Simulator

A CLI tool that simulates automated, policy-based container checkpointing for Kubernetes — built as a proof of concept for my GSoC 2026 proposal: **Kubernetes Operator for Automated Checkpointing**.

## Why This Exists

The [Checkpoint/Restore Operator](https://github.com/checkpoint-restore/checkpoint-restore-operator) currently only **manages** existing checkpoints. It cannot **create** them automatically based on triggers.

This tool simulates three types of automated checkpoint triggers I propose to implement in GSoC 2026:

| Trigger Type | Description |
|---|---|
| **Schedule** | Cron-based — checkpoint every N hours/minutes |
| **CPU Threshold** | Resource-based — checkpoint when CPU exceeds limit |
| **K8s Events** | Event-based — checkpoint before node drain/eviction |

---

## Installation
```bash
git clone https://github.com/shivakumar2006/auto-checkpoint
cd auto-checkpoint
go mod tidy
go build -o auto-checkpoint .
```

---

## Usage

### 1. Schedule Mode — Time Based
```bash
./auto-checkpoint --mode schedule --container myapp --cron "*/2 * * * *"
```

**Output:**
```
⏰ Schedule Mode Active
   Cron Expression : */2 * * * *
   Container       : myapp

🟢 Scheduler running... Press Ctrl+C to stop

✅ [2026-03-27 10:02:00] CHECKPOINT TRIGGERED
   📦 Container  : myapp
   🔧 Trigger    : Scheduled (cron)
   💾 Action     : POST /checkpoint/myapp
   📁 Archive    : checkpoint-myapp-2026-03-27T10-02-00.tar
```

---

### 2. CPU Monitor Mode — Resource Based
```bash
./auto-checkpoint --mode cpu --container myapp --threshold 80
```

**Output:**
```
📊 CPU Monitor Mode Active
   Container  : myapp
   Threshold  : 80%

📈 [10:02:03] CPU: [░░░░░░░░░░░░        ] 42.3%
📈 [10:02:06] CPU: [████████████████████] 94.7%

🚨 [10:02:06] THRESHOLD BREACHED — CHECKPOINT TRIGGERED
   📊 CPU Usage  : 94.7%
   📁 Archive    : checkpoint-myapp-2026-03-27T10-02-06.tar
```

---

### 3. Event Watcher Mode — Kubernetes Events
```bash
# Specific event
./auto-checkpoint --mode event --container myapp --event node-drain

# Watch all events
./auto-checkpoint --mode event --container myapp --event all
```

**Supported Events:**
- `node-drain` — Node maintenance/drain
- `pod-eviction` — Resource pressure eviction  
- `preemption` — Higher priority pod preemption
- `oom` — Out of memory kill
- `all` — Watch all event types

---

## Flags

| Flag | Default | Description |
|---|---|---|
| `--mode` | required | `schedule` \| `cpu` \| `event` |
| `--container` | `myapp` | Container name to checkpoint |
| `--cron` | `*/2 * * * *` | Cron expression (schedule mode) |
| `--threshold` | `80` | CPU % threshold (cpu mode) |
| `--event` | `node-drain` | Event type (event mode) |

---

## Key Features

✅ **Cooldown mechanism** — prevents excessive checkpoint creation  
✅ **Graceful shutdown** — Ctrl+C stops cleanly  
✅ **Realistic simulation** — mimics actual K8s checkpoint API calls  
✅ **Progress bar** — visual CPU usage indicator  
✅ **Edge case handling** — cooldown, invalid inputs, unknown events  

---

## Connection to GSoC Proposal

This tool directly demonstrates the three trigger systems I propose to implement inside the Checkpoint/Restore Operator:
```
This CLI         →    GSoC Implementation
─────────────────────────────────────────
scheduler/cron.go  →  robfig/cron in controller
monitor/cpu.go     →  Kubernetes Metrics API
events/watcher.go  →  Extended PodWatcher
```

The production implementation will use real Kubernetes APIs — this simulator proves the concept and logic works correctly.

---

## Tech Stack

- **Go** — core language
- **robfig/cron** — cron scheduling
- **Standard library** — flag, os/signal, time, math/rand

---

## Author

**Shiva** — GSoC 2026 Applicant  
GitHub: [github.com/shivakumar2006](https://github.com/shivakumar2006)  
Proposal: Kubernetes Operator for Automated Checkpointing — CRIU Organization