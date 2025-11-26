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

	inputStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Bold(true).
			Padding(1, 2)

	routingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFA500")).
			Bold(true).
			Padding(0, 2)
)

// View renders the UI
func (m Model) View() string {
	if m.err != nil {
		return errorStyle.Render(fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err))
	}

	// Handle input modes
	if m.inputMode != InputNone {
		return m.renderInputMode()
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
	b.WriteString(m.renderSection("Active Loopbacks", ViewLoopbacks, m.loopbacks))
	b.WriteString("\n")

	// Temporary message (if any)
	if m.message != "" {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render("⚠ " + m.message))
		b.WriteString("\n")
	}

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
	case []models.Loopback:
		if len(v) == 0 {
			b.WriteString(itemStyle.Render("(No active loopbacks)"))
			b.WriteString("\n")
		} else {
			for i, loopback := range v {
				b.WriteString(m.renderLoopback(loopback, i, view))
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

	virtualIndicator := ""
	if sink.IsVirtual {
		virtualIndicator = " [VIRTUAL]"
	}

	line := fmt.Sprintf("%s  %s%s%s", sink.Description, volumeBar, muteIndicator, virtualIndicator)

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

	virtualIndicator := ""
	if source.IsVirtual {
		virtualIndicator = " [VIRTUAL]"
	}

	// Add type indicator to distinguish monitors from physical inputs
	typeIndicator := ""
	isMonitor := len(source.Name) > 8 && source.Name[len(source.Name)-8:] == ".monitor"
	if isMonitor {
		typeIndicator = " 🔊" // Monitor (output capture)
	} else if !source.IsVirtual {
		typeIndicator = " 🎤" // Physical microphone
	}

	line := fmt.Sprintf("%s%s  %s%s%s", source.Description, typeIndicator, volumeBar, muteIndicator, virtualIndicator)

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

// renderLoopback renders a single loopback
func (m Model) renderLoopback(loopback models.Loopback, index int, view ViewMode) string {
	isSelected := m.currentView == view && m.cursor == index

	line := loopback.Description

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
	baseHelp := "↑/↓: navigate  ←/→: volume  Tab: switch  M: mute  R: refresh"

	switch m.currentView {
	case ViewSinks, ViewSources:
		return helpStyle.Render(baseHelp + "  C: create  D: delete  L: loopback  X: quick mix  Q: quit")
	case ViewSinkInputs, ViewSourceOutputs:
		return helpStyle.Render(baseHelp + "  Enter: route app  Q: quit")
	case ViewLoopbacks:
		return helpStyle.Render(baseHelp + "  D: delete loopback  Q: quit")
	}

	return helpStyle.Render(baseHelp + "  Q: quit")
}

// renderInputMode renders the input mode UI
func (m Model) renderInputMode() string {
	var b strings.Builder

	switch m.inputMode {
	case InputCreateSink:
		b.WriteString(inputStyle.Render(" Create Virtual Output Device "))
		b.WriteString("\n\n")
		b.WriteString("Enter device name: ")
		b.WriteString(m.inputValue)
		b.WriteString("_\n\n")
		b.WriteString(helpStyle.Render("Enter: create  Esc: cancel"))

	case InputCreateSource:
		b.WriteString(inputStyle.Render(" Create Virtual Input Device "))
		b.WriteString("\n\n")
		b.WriteString("Enter device name: ")
		b.WriteString(m.inputValue)
		b.WriteString("_\n\n")
		b.WriteString(helpStyle.Render("Enter: create  Esc: cancel"))

	case InputRouteSinkInput:
		if m.cursor >= len(m.sinkInputs) {
			return "Error: Invalid selection"
		}
		app := m.sinkInputs[m.cursor]
		b.WriteString(inputStyle.Render(fmt.Sprintf(" Route: %s ", app.AppName)))
		b.WriteString("\n\n")
		b.WriteString("Select destination output device:\n\n")

		for i, sink := range m.sinks {
			if i == m.routingCursor {
				b.WriteString(routingStyle.Render(fmt.Sprintf("▶ %s\n", sink.Description)))
			} else {
				b.WriteString(itemStyle.Render(fmt.Sprintf("  %s\n", sink.Description)))
			}
		}

		b.WriteString("\n")
		b.WriteString(helpStyle.Render("↑/↓: navigate  Enter: confirm  Esc: cancel"))

	case InputRouteSourceOutput:
		if m.cursor >= len(m.sourceOutputs) {
			return "Error: Invalid selection"
		}
		app := m.sourceOutputs[m.cursor]
		b.WriteString(inputStyle.Render(fmt.Sprintf(" Route: %s ", app.AppName)))
		b.WriteString("\n\n")
		b.WriteString("Select destination input device:\n\n")

		for i, source := range m.sources {
			if i == m.routingCursor {
				b.WriteString(routingStyle.Render(fmt.Sprintf("▶ %s\n", source.Description)))
			} else {
				b.WriteString(itemStyle.Render(fmt.Sprintf("  %s\n", source.Description)))
			}
		}

		b.WriteString("\n")
		b.WriteString(helpStyle.Render("↑/↓: navigate  Enter: confirm  Esc: cancel"))

	case InputCreateLoopback:
		if m.loopbackStep == 0 {
			b.WriteString(inputStyle.Render(" Create Loopback "))
			b.WriteString("\n\n")
			b.WriteString("Step 1: Select SOURCE (what to loop FROM):\n\n")

			for i, source := range m.sources {
				// Add type indicator
				typeIndicator := ""
				isMonitor := len(source.Name) > 8 && source.Name[len(source.Name)-8:] == ".monitor"
				if isMonitor {
					typeIndicator = " 🔊"
				} else if !source.IsVirtual {
					typeIndicator = " 🎤"
				}

				if i == m.routingCursor {
					b.WriteString(routingStyle.Render(fmt.Sprintf("▶ %s%s\n", source.Description, typeIndicator)))
				} else {
					b.WriteString(itemStyle.Render(fmt.Sprintf("  %s%s\n", source.Description, typeIndicator)))
				}
			}

			b.WriteString("\n")
			b.WriteString(helpStyle.Render("↑/↓: navigate  Enter: next  Esc: cancel"))
		} else {
			sourceName := ""
			if m.loopbackSource < len(m.sources) {
				sourceName = m.sources[m.loopbackSource].Description
			}
			b.WriteString(inputStyle.Render(" Create Loopback "))
			b.WriteString("\n\n")
			b.WriteString(fmt.Sprintf("From: %s\n\n", sourceName))
			b.WriteString("Step 2: Select SINK (what to loop TO):\n\n")

			for i, sink := range m.sinks {
				if i == m.routingCursor {
					b.WriteString(routingStyle.Render(fmt.Sprintf("▶ %s\n", sink.Description)))
				} else {
					b.WriteString(itemStyle.Render(fmt.Sprintf("  %s\n", sink.Description)))
				}
			}

			b.WriteString("\n")
			b.WriteString(helpStyle.Render("↑/↓: navigate  Enter: create  Esc: cancel"))
		}

	case InputQuickMix:
		if m.quickMixStep == 0 {
			// Step 0: Enter name
			b.WriteString(inputStyle.Render(" Quick Mix Setup "))
			b.WriteString("\n\n")
			b.WriteString("Step 1: Enter mix name: ")
			b.WriteString(m.quickMixName)
			b.WriteString("_\n\n")
			b.WriteString(helpStyle.Render("Type name  Enter: next  Esc: cancel"))
		} else if m.quickMixStep == 1 {
			// Step 1: Select sources to mix
			b.WriteString(inputStyle.Render(fmt.Sprintf(" Quick Mix: %s ", m.quickMixName)))
			b.WriteString("\n\n")
			b.WriteString("Step 2: Select sources to MIX (Space to toggle):\n\n")

			for i, source := range m.sources {
				selected := false
				for _, idx := range m.quickMixSources {
					if idx == i {
						selected = true
						break
					}
				}

				prefix := "  "
				if i == m.routingCursor {
					prefix = "▶ "
				}

				checkbox := "[ ]"
				if selected {
					checkbox = "[✓]"
				}

				// Add type indicator to distinguish monitors from physical inputs
				typeIndicator := ""
				isMonitor := len(source.Name) > 8 && source.Name[len(source.Name)-8:] == ".monitor"
				if isMonitor {
					typeIndicator = " 🔊" // Monitor (output capture)
				} else if !source.IsVirtual {
					typeIndicator = " 🎤" // Physical microphone
				}

				line := fmt.Sprintf("%s%s %s%s\n", prefix, checkbox, source.Description, typeIndicator)
				if i == m.routingCursor {
					b.WriteString(routingStyle.Render(line))
				} else {
					b.WriteString(itemStyle.Render(line))
				}
			}

			b.WriteString("\n")
			b.WriteString(helpStyle.Render(fmt.Sprintf("↑/↓: navigate  Space: toggle  Enter: next (%d selected)  Esc: cancel", len(m.quickMixSources))))
		} else {
			// Step 2: Select output
			b.WriteString(inputStyle.Render(fmt.Sprintf(" Quick Mix: %s ", m.quickMixName)))
			b.WriteString("\n\n")
			b.WriteString(fmt.Sprintf("Mixing %d sources\n\n", len(m.quickMixSources)))
			b.WriteString("Step 3: Select OUTPUT device (where to hear the mix):\n\n")

			for i, sink := range m.sinks {
				if i == m.routingCursor {
					b.WriteString(routingStyle.Render(fmt.Sprintf("▶ %s\n", sink.Description)))
				} else {
					b.WriteString(itemStyle.Render(fmt.Sprintf("  %s\n", sink.Description)))
				}
			}

			b.WriteString("\n")
			b.WriteString(helpStyle.Render("↑/↓: navigate  Enter: create mix  Esc: cancel"))
		}
	}

	return b.String()
}
