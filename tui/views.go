package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/koo04/pulsemeeter-go/models"
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	activeTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FAFAFA")).
				Background(lipgloss.Color("#FF5F87")).
				Padding(0, 1)

	itemStyle = lipgloss.NewStyle().
			Padding(0, 2)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF5F87")).
				Bold(true).
				Padding(0, 2)

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Padding(1, 0, 0, 2)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true)
)

// View renders the UI
func (m Model) View() string {
	if m.err != nil {
		return errorStyle.Render(fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err))
	}

	var b strings.Builder

	// Header
	b.WriteString(titleStyle.Render(" PulseMeeter "))
	b.WriteString("\n\n")

	// Render each section
	b.WriteString(m.renderSection("Output Devices (Sinks)", ViewSinks, m.sinks))
	b.WriteString("\n")
	b.WriteString(m.renderSection("Input Devices (Sources)", ViewSources, m.sources))
	b.WriteString("\n")
	b.WriteString(m.renderSection("Applications Playing Audio", ViewSinkInputs, m.sinkInputs))
	b.WriteString("\n")
	b.WriteString(m.renderSection("Applications Recording Audio", ViewSourceOutputs, m.sourceOutputs))
	b.WriteString("\n")

	// Help text
	b.WriteString(m.renderHelp())

	return b.String()
}

// renderSection renders a section of devices/applications
func (m Model) renderSection(title string, view ViewMode, items interface{}) string {
	var b strings.Builder

	// Section title
	if m.currentView == view {
		b.WriteString(activeTitleStyle.Render(fmt.Sprintf(" %s ", title)))
	} else {
		b.WriteString(titleStyle.Render(fmt.Sprintf(" %s ", title)))
	}
	b.WriteString("\n")

	// Render items based on type
	switch v := items.(type) {
	case []models.Sink:
		if len(v) == 0 {
			b.WriteString(itemStyle.Render("(No devices found)"))
			b.WriteString("\n")
		} else {
			for i, sink := range v {
				b.WriteString(m.renderSink(sink, i, view))
			}
		}
	case []models.Source:
		if len(v) == 0 {
			b.WriteString(itemStyle.Render("(No devices found)"))
			b.WriteString("\n")
		} else {
			for i, source := range v {
				b.WriteString(m.renderSource(source, i, view))
			}
		}
	case []models.SinkInput:
		if len(v) == 0 {
			b.WriteString(itemStyle.Render("(No applications currently playing audio)"))
			b.WriteString("\n")
		} else {
			for i, input := range v {
				b.WriteString(m.renderSinkInput(input, i, view))
			}
		}
	case []models.SourceOutput:
		if len(v) == 0 {
			b.WriteString(itemStyle.Render("(No applications currently recording audio)"))
			b.WriteString("\n")
		} else {
			for i, output := range v {
				b.WriteString(m.renderSourceOutput(output, i, view))
			}
		}
	}

	return b.String()
}

// renderSink renders a single sink
func (m Model) renderSink(sink models.Sink, index int, view ViewMode) string {
	isSelected := m.currentView == view && m.cursor == index

	// Build the display string
	volumeBar := renderVolumeBar(sink.Volume, sink.Muted)
	muteIndicator := ""
	if sink.Muted {
		muteIndicator = " [MUTED]"
	}

	line := fmt.Sprintf("%s  %s%s", sink.Description, volumeBar, muteIndicator)

	// Apply styling
	if sink.Muted {
		line = mutedStyle.Render(line)
	}

	if isSelected {
		return selectedItemStyle.Render("▶ "+line) + "\n"
	}
	return itemStyle.Render("  "+line) + "\n"
}

// renderSource renders a single source
func (m Model) renderSource(source models.Source, index int, view ViewMode) string {
	isSelected := m.currentView == view && m.cursor == index

	volumeBar := renderVolumeBar(source.Volume, source.Muted)
	muteIndicator := ""
	if source.Muted {
		muteIndicator = " [MUTED]"
	}

	line := fmt.Sprintf("%s  %s%s", source.Description, volumeBar, muteIndicator)

	if source.Muted {
		line = mutedStyle.Render(line)
	}

	if isSelected {
		return selectedItemStyle.Render("▶ "+line) + "\n"
	}
	return itemStyle.Render("  "+line) + "\n"
}

// renderSinkInput renders a single sink input (application)
func (m Model) renderSinkInput(input models.SinkInput, index int, view ViewMode) string {
	isSelected := m.currentView == view && m.cursor == index

	volumeBar := renderVolumeBar(input.Volume, input.Muted)
	muteIndicator := ""
	if input.Muted {
		muteIndicator = " [MUTED]"
	}

	line := fmt.Sprintf("%s (%s)  %s%s", input.Name, input.AppName, volumeBar, muteIndicator)

	if input.Muted {
		line = mutedStyle.Render(line)
	}

	if isSelected {
		return selectedItemStyle.Render("▶ "+line) + "\n"
	}
	return itemStyle.Render("  "+line) + "\n"
}

// renderSourceOutput renders a single source output (application)
func (m Model) renderSourceOutput(output models.SourceOutput, index int, view ViewMode) string {
	isSelected := m.currentView == view && m.cursor == index

	volumeBar := renderVolumeBar(output.Volume, output.Muted)
	muteIndicator := ""
	if output.Muted {
		muteIndicator = " [MUTED]"
	}

	line := fmt.Sprintf("%s (%s)  %s%s", output.Name, output.AppName, volumeBar, muteIndicator)

	if output.Muted {
		line = mutedStyle.Render(line)
	}

	if isSelected {
		return selectedItemStyle.Render("▶ "+line) + "\n"
	}
	return itemStyle.Render("  "+line) + "\n"
}

// renderVolumeBar creates a visual volume bar
func renderVolumeBar(volume float32, muted bool) string {
	const barLength = 10
	percentage := int(volume * 100)

	// Clamp percentage between 0-100
	if percentage > 100 {
		percentage = 100
	} else if percentage < 0 {
		percentage = 0
	}

	filled := int(float32(barLength) * volume)
	if filled > barLength {
		filled = barLength
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", barLength-filled)

	return fmt.Sprintf("[%s] %3d%%", bar, percentage)
}

// renderHelp renders the help text
func (m Model) renderHelp() string {
	return helpStyle.Render(
		"↑/↓: navigate  ←/→: volume  Tab: switch section  M: mute  R: refresh  Q: quit",
	)
}
