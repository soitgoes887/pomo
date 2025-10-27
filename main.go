package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

type model struct {
	totalDuration     time.Duration
	remaining         time.Duration
	startTime         time.Time
	quitting          bool
	completed         bool
	weeklyAvgMinutes  float64
	weeklyTotalMinutes int
}

func initialModel(minutes int) model {
	duration := time.Duration(minutes) * time.Minute
	avgMinutes, totalMinutes := getWeeklyStats()
	return model{
		totalDuration:     duration,
		remaining:         duration,
		startTime:         time.Now(),
		weeklyAvgMinutes:  avgMinutes,
		weeklyTotalMinutes: totalMinutes,
	}
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}

	case tickMsg:
		m.remaining -= time.Millisecond * 100
		if m.remaining <= 0 {
			m.remaining = 0
			m.quitting = true
			m.completed = true
			return m, tea.Quit
		}
		return m, tickCmd()
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		if m.remaining <= 0 {
			return lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("10")).
				Render("\n✓ Pomodoro completed! Great work!\n\n")
		}
		return "\nStopped.\n"
	}

	// Calculate percentage remaining
	percentage := float64(m.remaining) / float64(m.totalDuration)

	// Draw the pie chart
	pie := drawPieChart(percentage, 30)

	// Format time remaining
	minutes := int(m.remaining.Minutes())
	seconds := int(m.remaining.Seconds()) % 60
	timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)

	// Style the time
	timeStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("12")).
		PaddingTop(1).
		PaddingBottom(1)

	// Calculate end time
	endTime := m.startTime.Add(m.totalDuration)

	// Format start time and date
	startTimeStr := fmt.Sprintf("Start: %s, %s",
		m.startTime.Format("Mon Jan 2, 2006"),
		m.startTime.Format("3:04 PM"))

	// Format end time
	endTimeStr := fmt.Sprintf("End:   %s", endTime.Format("3:04 PM"))

	// Format weekly stats
	var statsStr string
	if m.weeklyTotalMinutes > 0 {
		statsStr = fmt.Sprintf("\nLast 7 days - Avg: %.0f min | Total: %d min",
			m.weeklyAvgMinutes, m.weeklyTotalMinutes)
	}

	// Style the time info
	timeInfoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("7")).
		PaddingTop(1)

	statsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("6")).
		PaddingTop(1)

	// Instructions
	instructions := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		PaddingTop(1).
		Render("Press 'q' or 'Esc' to quit")

	var output string
	if statsStr != "" {
		output = fmt.Sprintf("\n%s\n\n%s\n\n%s\n%s%s\n%s\n",
			pie,
			timeStyle.Render(timeStr),
			timeInfoStyle.Render(startTimeStr),
			timeInfoStyle.Render(endTimeStr),
			statsStyle.Render(statsStr),
			instructions)
	} else {
		output = fmt.Sprintf("\n%s\n\n%s\n\n%s\n%s\n%s\n",
			pie,
			timeStyle.Render(timeStr),
			timeInfoStyle.Render(startTimeStr),
			timeInfoStyle.Render(endTimeStr),
			instructions)
	}

	return output
}

// drawPieChart creates a circular pie chart that decreases clockwise
func drawPieChart(percentage float64, size int) string {
	if size%2 == 0 {
		size++ // Make it odd for better centering
	}

	center := size / 2
	radius := float64(size) / 2.0

	var result string

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// Calculate distance from center with aspect ratio correction
			// Terminal characters are ~2x taller than wide, so scale dy by 2.0
			dx := float64(x) - float64(center)
			dy := (float64(y) - float64(center)) * 2.0
			distance := math.Sqrt(dx*dx + dy*dy)

			// Check if point is within the circle
			if distance <= radius {
				// Calculate angle starting from top, going clockwise
				angle := math.Atan2(dy, dx)
				// Adjust to start from top (subtract π/2) and normalize to 0-1 range
				normalizedAngle := (angle + math.Pi/2) / (2 * math.Pi)
				if normalizedAngle < 0 {
					normalizedAngle += 1
				}

				// Fill from top clockwise - as percentage decreases, unfilled part grows clockwise
				if normalizedAngle >= 1-percentage {
					result += lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render("●")
				} else {
					result += lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("○")
				}
			} else {
				result += " "
			}
		}
		result += "\n"
	}

	// Center the pie chart
	style := lipgloss.NewStyle().Align(lipgloss.Center)
	return style.Render(result)
}

// getWeeklyStats calculates statistics from the last 7 days of logged sessions
func getWeeklyStats() (avgMinutes float64, totalMinutes int) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return 0, 0
	}

	logPath := homeDir + "/.pomo-sessions.txt"
	f, err := os.Open(logPath)
	if err != nil {
		return 0, 0
	}
	defer f.Close()

	now := time.Now()
	oneWeekAgo := now.AddDate(0, 0, -7)

	var sessionsThisWeek []int
	scanner := bufio.NewScanner(f)
	var currentDate time.Time
	var currentDuration int

	for scanner.Scan() {
		line := scanner.Text()

		// Parse date line
		if strings.HasPrefix(line, "Date:") {
			dateStr := strings.TrimSpace(strings.TrimPrefix(line, "Date:"))
			parsedDate, err := time.Parse("Monday, January 2, 2006", dateStr)
			if err != nil {
				continue
			}
			currentDate = parsedDate
		}

		// Parse duration line
		if strings.HasPrefix(line, "Duration:") {
			durationStr := strings.TrimSpace(strings.TrimPrefix(line, "Duration:"))
			durationStr = strings.TrimSuffix(durationStr, " minutes")
			duration, err := strconv.Atoi(strings.TrimSpace(durationStr))
			if err != nil {
				continue
			}
			currentDuration = duration

			// If this session is within the last week, add it
			if !currentDate.IsZero() && currentDate.After(oneWeekAgo) {
				sessionsThisWeek = append(sessionsThisWeek, currentDuration)
			}
		}
	}

	if len(sessionsThisWeek) == 0 {
		return 0, 0
	}

	// Calculate total and average
	for _, duration := range sessionsThisWeek {
		totalMinutes += duration
	}
	avgMinutes = float64(totalMinutes) / float64(len(sessionsThisWeek))

	return avgMinutes, totalMinutes
}

// logSession appends the completed session to the log file
func logSession(startTime time.Time, duration time.Duration) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	logPath := homeDir + "/.pomo-sessions.txt"
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	endTime := startTime.Add(duration)
	durationMinutes := int(duration.Minutes())

	logEntry := fmt.Sprintf("Date:     %s\n", startTime.Format("Monday, January 2, 2006"))
	logEntry += fmt.Sprintf("Start:    %s\n", startTime.Format("3:04 PM"))
	logEntry += fmt.Sprintf("End:      %s\n", endTime.Format("3:04 PM"))
	logEntry += fmt.Sprintf("Duration: %d minutes\n", durationMinutes)
	logEntry += "---\n\n"

	_, err = f.WriteString(logEntry)
	return err
}

func main() {
	if len(os.Args) < 3 || os.Args[1] != "start" {
		fmt.Println("Usage: pomo start <minutes>")
		fmt.Println("Example: pomo start 25")
		os.Exit(1)
	}

	minutes, err := strconv.Atoi(os.Args[2])
	if err != nil || minutes <= 0 {
		fmt.Println("Error: Please provide a valid number of minutes")
		os.Exit(1)
	}

	m := initialModel(minutes)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// If the session was completed successfully, log it
	if finalModel, ok := finalModel.(model); ok && finalModel.completed {
		if err := logSession(finalModel.startTime, finalModel.totalDuration); err != nil {
			fmt.Printf("Warning: Could not log session: %v\n", err)
		}
	}
}
