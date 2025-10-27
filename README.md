# Pomo - Pomodoro Timer CLI

A beautiful command-line Pomodoro timer with a visual pie chart countdown.

## Features

- Simple CLI interface with `start` command
- Visual pie chart that decreases clockwise as time progresses
- Real-time countdown display
- Displays start time, date, and end time
- **Weekly statistics**: Shows average focus time and total minutes for the last 7 days
- Automatic session logging to track your focus periods
- Color-coded interface
- Keyboard controls (q/Esc to quit)

## Installation

Build the application:

```bash
go build -o pomo
```

## Usage

Start a Pomodoro timer with the desired duration in minutes:

```bash
./pomo start <minutes>
```

### Examples

Start a 25-minute Pomodoro session:
```bash
./pomo start 25
```

Start a 90-minute deep work session:
```bash
./pomo start 90
```

Start a 5-minute break:
```bash
./pomo start 5
```

## Controls

- `q` or `Esc` - Quit the timer
- `Ctrl+C` - Force quit

## How it works

The timer displays a circular pie chart that starts full and decreases clockwise as time passes. The remaining time is displayed below the chart in MM:SS format.

Below the countdown, you'll see:
- Start date and time
- Expected end time
- **Weekly statistics** (if you have logged sessions): Average focus time and total focused minutes from the last 7 days

When the timer completes, you'll see a completion message and the session is automatically logged.

## Session Logging

Completed Pomodoro sessions are automatically logged to `~/.pomo-sessions.txt` in a human-readable format. Each entry includes:

- Date
- Start time
- End time
- Duration in minutes

Sessions that are manually quit (before completion) are not logged. Only fully completed sessions are recorded.

Example log format:
```
Date:     Monday, January 27, 2025
Start:    2:30 PM
End:      4:00 PM
Duration: 90 minutes
---
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions
