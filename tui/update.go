package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/koo04/pulsemeeter-go/models"
)

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		// Periodic refresh every 2 seconds
		return m, tea.Batch(loadDevices(m.pulseClient), tickCmd())

	case devicesLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.sinks = msg.sinks
		m.sources = msg.sources
		m.sinkInputs = msg.sinkInputs
		m.sourceOutputs = msg.sourceOutputs
		m.loopbacks = msg.loopbacks

		// Reset cursor if it's out of bounds
		if m.cursor >= m.getCurrentListLength() {
			m.cursor = 0
		}
		return m, nil

	case clearMessageMsg:
		m.message = ""
		return m, nil

	case setupMixLoopbacksMsg:
		// Find the mix sink that was just created
		var mixSink *models.Sink
		for i := range m.sinks {
			if m.sinks[i].Name == msg.mixName {
				mixSink = &m.sinks[i]
				break
			}
		}

		if mixSink == nil {
			m.message = "Failed to find mix sink"
			return m, clearMessageCmd()
		}

		// Create loopbacks from selected sources to the mix sink
		for _, srcIdx := range msg.sourceIdxs {
			if srcIdx < len(m.sources) {
				source := m.sources[srcIdx]
				m.pulseClient.CreateLoopback(source.Name, mixSink.Name)
			}
		}

		// Create loopback from mix monitor to output sink
		if msg.outputIdx < len(m.sinks) {
			outputSink := m.sinks[msg.outputIdx]
			mixMonitor := mixSink.Name + ".monitor"
			m.pulseClient.CreateLoopback(mixMonitor, outputSink.Name)
		}

		m.message = fmt.Sprintf("Mix '%s' created with %d sources", m.quickMixName, len(msg.sourceIdxs))
		m.inputMode = InputNone
		return m, clearMessageCmd()
	}

	return m, nil
}

// handleKeyPress processes keyboard input
func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Handle input modes (creating devices, routing)
	if m.inputMode != InputNone {
		return m.handleInputMode(msg)
	}

	// Check for quit keys first
	if key.Matches(msg, m.keys.Quit) {
		return m, tea.Quit
	}

	// Manual refresh
	if key.Matches(msg, m.keys.Refresh) {
		return m, loadDevices(m.pulseClient)
	}

	// Create virtual device
	if key.Matches(msg, m.keys.Create) {
		return m.handleCreateCommand()
	}

	// Delete virtual device
	if key.Matches(msg, m.keys.Delete) {
		return m.handleDeleteCommand()
	}

	// Route application
	if key.Matches(msg, m.keys.Route) {
		return m.handleRouteCommand()
	}

	// Create loopback
	if key.Matches(msg, m.keys.Loopback) {
		return m.handleLoopbackCommand()
	}

	// Quick Mix
	if key.Matches(msg, m.keys.QuickMix) {
		return m.handleQuickMixCommand()
	}

	// Navigation
	if key.Matches(msg, m.keys.Up) {
		m.cursor--
		if m.cursor < 0 {
			m.cursor = m.getCurrentListLength() - 1
		}
		return m, nil
	}

	if key.Matches(msg, m.keys.Down) {
		m.cursor++
		if m.cursor >= m.getCurrentListLength() {
			m.cursor = 0
		}
		return m, nil
	}

	// Switch section
	if key.Matches(msg, m.keys.Tab) {
		m.currentView = (m.currentView + 1) % 5
		m.cursor = 0
		return m, nil
	}

	// Volume control and mute
	switch m.currentView {
	case ViewSinks:
		return m.handleSinkControl(msg)
	case ViewSources:
		return m.handleSourceControl(msg)
	case ViewSinkInputs:
		return m.handleSinkInputControl(msg)
	case ViewSourceOutputs:
		return m.handleSourceOutputControl(msg)
	}

	return m, nil
}

// handleSinkControl handles volume/mute for sinks
func (m Model) handleSinkControl(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if len(m.sinks) == 0 || m.cursor >= len(m.sinks) {
		return m, nil
	}

	sink := &m.sinks[m.cursor]

	if key.Matches(msg, m.keys.Left) {
		newVolume := sink.Volume - 0.05
		if newVolume < 0 {
			newVolume = 0
		}
		// Update PulseAudio
		if err := m.pulseClient.SetSinkVolume(sink.Index, newVolume); err == nil {
			sink.Volume = newVolume
		}
		return m, loadDevices(m.pulseClient)
	}

	if key.Matches(msg, m.keys.Right) {
		newVolume := sink.Volume + 0.05
		if newVolume > 1.5 {
			newVolume = 1.5
		}
		// Update PulseAudio
		if err := m.pulseClient.SetSinkVolume(sink.Index, newVolume); err == nil {
			sink.Volume = newVolume
		}
		return m, loadDevices(m.pulseClient)
	}

	if key.Matches(msg, m.keys.Mute) {
		newMuted := !sink.Muted
		// Update PulseAudio
		if err := m.pulseClient.SetSinkMute(sink.Index, newMuted); err == nil {
			sink.Muted = newMuted
		}
		return m, loadDevices(m.pulseClient)
	}

	return m, nil
}

// handleSourceControl handles volume/mute for sources
func (m Model) handleSourceControl(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if len(m.sources) == 0 || m.cursor >= len(m.sources) {
		return m, nil
	}

	source := &m.sources[m.cursor]

	if key.Matches(msg, m.keys.Left) {
		newVolume := source.Volume - 0.05
		if newVolume < 0 {
			newVolume = 0
		}
		if err := m.pulseClient.SetSourceVolume(source.Index, newVolume); err == nil {
			source.Volume = newVolume
		}
		return m, loadDevices(m.pulseClient)
	}

	if key.Matches(msg, m.keys.Right) {
		newVolume := source.Volume + 0.05
		if newVolume > 1.5 {
			newVolume = 1.5
		}
		if err := m.pulseClient.SetSourceVolume(source.Index, newVolume); err == nil {
			source.Volume = newVolume
		}
		return m, loadDevices(m.pulseClient)
	}

	if key.Matches(msg, m.keys.Mute) {
		newMuted := !source.Muted
		if err := m.pulseClient.SetSourceMute(source.Index, newMuted); err == nil {
			source.Muted = newMuted
		}
		return m, loadDevices(m.pulseClient)
	}

	return m, nil
}

// handleSinkInputControl handles volume/mute for sink inputs
func (m Model) handleSinkInputControl(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if len(m.sinkInputs) == 0 || m.cursor >= len(m.sinkInputs) {
		return m, nil
	}

	input := &m.sinkInputs[m.cursor]

	if key.Matches(msg, m.keys.Left) {
		newVolume := input.Volume - 0.05
		if newVolume < 0 {
			newVolume = 0
		}
		if err := m.pulseClient.SetSinkInputVolume(input.Index, newVolume); err == nil {
			input.Volume = newVolume
		}
		return m, loadDevices(m.pulseClient)
	}

	if key.Matches(msg, m.keys.Right) {
		newVolume := input.Volume + 0.05
		if newVolume > 1.5 {
			newVolume = 1.5
		}
		if err := m.pulseClient.SetSinkInputVolume(input.Index, newVolume); err == nil {
			input.Volume = newVolume
		}
		return m, loadDevices(m.pulseClient)
	}

	if key.Matches(msg, m.keys.Mute) {
		newMuted := !input.Muted
		if err := m.pulseClient.SetSinkInputMute(input.Index, newMuted); err == nil {
			input.Muted = newMuted
		}
		return m, loadDevices(m.pulseClient)
	}

	return m, nil
}

// handleSourceOutputControl handles volume/mute for source outputs
func (m Model) handleSourceOutputControl(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if len(m.sourceOutputs) == 0 || m.cursor >= len(m.sourceOutputs) {
		return m, nil
	}

	output := &m.sourceOutputs[m.cursor]

	if key.Matches(msg, m.keys.Left) {
		newVolume := output.Volume - 0.05
		if newVolume < 0 {
			newVolume = 0
		}
		if err := m.pulseClient.SetSourceOutputVolume(output.Index, newVolume); err == nil {
			output.Volume = newVolume
		}
		return m, loadDevices(m.pulseClient)
	}

	if key.Matches(msg, m.keys.Right) {
		newVolume := output.Volume + 0.05
		if newVolume > 1.5 {
			newVolume = 1.5
		}
		if err := m.pulseClient.SetSourceOutputVolume(output.Index, newVolume); err == nil {
			output.Volume = newVolume
		}
		return m, loadDevices(m.pulseClient)
	}

	if key.Matches(msg, m.keys.Mute) {
		newMuted := !output.Muted
		if err := m.pulseClient.SetSourceOutputMute(output.Index, newMuted); err == nil {
			output.Muted = newMuted
		}
		return m, loadDevices(m.pulseClient)
	}

	return m, nil
}

// handleCreateCommand initiates virtual device creation
func (m Model) handleCreateCommand() (Model, tea.Cmd) {
	switch m.currentView {
	case ViewSinks:
		m.inputMode = InputCreateSink
		m.inputValue = ""
	case ViewSources:
		m.inputMode = InputCreateSource
		m.inputValue = ""
	}
	return m, nil
}

// handleDeleteCommand deletes a virtual device
func (m Model) handleDeleteCommand() (Model, tea.Cmd) {
	switch m.currentView {
	case ViewSinks:
		if len(m.sinks) > 0 && m.cursor < len(m.sinks) {
			sink := m.sinks[m.cursor]

			if !sink.IsVirtual {
				m.message = fmt.Sprintf("Cannot delete physical device: %s", sink.Description)
				return m, clearMessageCmd()
			}
			if sink.ModuleIndex == 4294967295 {
				m.message = fmt.Sprintf("Invalid module index for device: %s", sink.Description)
				return m, clearMessageCmd()
			}

			// Check if this is a mix (starts with "mix_")
			isMix := len(sink.Name) >= 4 && sink.Name[:4] == "mix_"

			// If this is a mix, delete all loopbacks first to prevent orphaned loopbacks
			if isMix && len(m.loopbacks) > 0 {
				for _, loopback := range m.loopbacks {
					m.pulseClient.DeleteVirtualDevice(loopback.ModuleIndex)
				}
			}

			// Delete the sink
			if err := m.pulseClient.DeleteVirtualDevice(sink.ModuleIndex); err != nil {
				m.message = fmt.Sprintf("Failed to delete device: %v", err)
				return m, clearMessageCmd()
			}

			// If deleting a virtual sink, also delete any associated remapped sources
			// Look for sources with names like "<sink_name>_remap" or "<sink_name>.monitor"
			for _, source := range m.sources {
				if source.IsVirtual {
					// Check if source name starts with the sink name
					if len(source.Name) > len(sink.Name) {
						prefix := source.Name[:len(sink.Name)]
						if prefix == sink.Name {
							// This source belongs to the sink we're deleting
							m.pulseClient.DeleteVirtualDevice(source.ModuleIndex)
						}
					}
				}
			}

			// Provide appropriate feedback message
			if isMix {
				m.message = fmt.Sprintf("Deleted mix: %s (loopbacks auto-cleaned)", sink.Description)
			} else {
				m.message = fmt.Sprintf("Deleted device: %s", sink.Description)
			}
			return m, tea.Batch(loadDevices(m.pulseClient), clearMessageCmd())
		}
	case ViewSources:
		if len(m.sources) > 0 && m.cursor < len(m.sources) {
			source := m.sources[m.cursor]

			if !source.IsVirtual {
				m.message = fmt.Sprintf("Cannot delete physical device: %s", source.Description)
				return m, clearMessageCmd()
			}
			if source.ModuleIndex == 4294967295 {
				m.message = fmt.Sprintf("Invalid module index for device: %s", source.Description)
				return m, clearMessageCmd()
			}
			if err := m.pulseClient.DeleteVirtualDevice(source.ModuleIndex); err != nil {
				m.message = fmt.Sprintf("Failed to delete device: %v", err)
				return m, clearMessageCmd()
			}
			m.message = fmt.Sprintf("Deleted device: %s", source.Description)
			return m, tea.Batch(loadDevices(m.pulseClient), clearMessageCmd())
		}
	case ViewLoopbacks:
		if len(m.loopbacks) > 0 && m.cursor < len(m.loopbacks) {
			loopback := m.loopbacks[m.cursor]

			if err := m.pulseClient.DeleteVirtualDevice(loopback.ModuleIndex); err != nil {
				m.message = fmt.Sprintf("Failed to delete loopback: %v", err)
				return m, clearMessageCmd()
			}
			m.message = fmt.Sprintf("Deleted loopback: %s", loopback.Description)
			return m, tea.Batch(loadDevices(m.pulseClient), clearMessageCmd())
		}
	}
	return m, nil
}

// handleRouteCommand initiates application routing mode
func (m Model) handleRouteCommand() (Model, tea.Cmd) {
	if m.currentView == ViewSinkInputs && len(m.sinkInputs) > 0 {
		m.inputMode = InputRouteSinkInput
		m.routingCursor = 0
	} else if m.currentView == ViewSourceOutputs && len(m.sourceOutputs) > 0 {
		m.inputMode = InputRouteSourceOutput
		m.routingCursor = 0
	}
	return m, nil
}

// handleLoopbackCommand initiates loopback creation
func (m Model) handleLoopbackCommand() (Model, tea.Cmd) {
	m.inputMode = InputCreateLoopback
	m.loopbackStep = 0
	m.routingCursor = 0
	return m, nil
}

// handleQuickMixCommand initiates quick mix setup
func (m Model) handleQuickMixCommand() (Model, tea.Cmd) {
	m.inputMode = InputQuickMix
	m.quickMixStep = 0
	m.quickMixName = ""
	m.quickMixSources = []int{}
	m.routingCursor = 0
	m.mixSelecting = false
	return m, nil
}

// handleInputMode handles keyboard input when in an input mode
func (m Model) handleInputMode(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Cancel input mode
		m.inputMode = InputNone
		m.inputValue = ""
		return m, nil

	case "enter":
		return m.handleInputSubmit()

	case "backspace":
		if m.inputMode == InputCreateSink || m.inputMode == InputCreateSource {
			if len(m.inputValue) > 0 {
				m.inputValue = m.inputValue[:len(m.inputValue)-1]
			}
		}
		if m.inputMode == InputQuickMix && m.quickMixStep == 0 {
			if len(m.quickMixName) > 0 {
				m.quickMixName = m.quickMixName[:len(m.quickMixName)-1]
			}
		}
		return m, nil

	case " ":
		// Space key to toggle source selection in quick mix
		if m.inputMode == InputQuickMix && m.quickMixStep == 1 {
			// Toggle selection of current source
			found := false
			for i, idx := range m.quickMixSources {
				if idx == m.routingCursor {
					// Remove from selection
					m.quickMixSources = append(m.quickMixSources[:i], m.quickMixSources[i+1:]...)
					found = true
					break
				}
			}
			if !found {
				// Add to selection
				m.quickMixSources = append(m.quickMixSources, m.routingCursor)
			}
		}
		return m, nil

	case "up", "k":
		if m.inputMode == InputRouteSinkInput || m.inputMode == InputRouteSourceOutput || m.inputMode == InputCreateLoopback || m.inputMode == InputQuickMix {
			m.routingCursor--
			if m.routingCursor < 0 {
				if m.inputMode == InputRouteSinkInput || (m.inputMode == InputCreateLoopback && m.loopbackStep == 1) || (m.inputMode == InputQuickMix && m.quickMixStep == 2) {
					m.routingCursor = len(m.sinks) - 1
				} else {
					m.routingCursor = len(m.sources) - 1
				}
			}
		}
		return m, nil

	case "down", "j":
		if m.inputMode == InputRouteSinkInput || m.inputMode == InputRouteSourceOutput || m.inputMode == InputCreateLoopback || m.inputMode == InputQuickMix {
			m.routingCursor++
			if m.inputMode == InputRouteSinkInput || (m.inputMode == InputCreateLoopback && m.loopbackStep == 1) || (m.inputMode == InputQuickMix && m.quickMixStep == 2) {
				if m.routingCursor >= len(m.sinks) {
					m.routingCursor = 0
				}
			} else {
				if m.routingCursor >= len(m.sources) {
					m.routingCursor = 0
				}
			}
		}
		return m, nil

	default:
		// Add character to input
		if m.inputMode == InputCreateSink || m.inputMode == InputCreateSource {
			if len(msg.String()) == 1 {
				m.inputValue += msg.String()
			}
		}
		if m.inputMode == InputQuickMix && m.quickMixStep == 0 {
			if len(msg.String()) == 1 {
				m.quickMixName += msg.String()
			}
		}
	}

	return m, nil
}

// handleInputSubmit processes the submitted input
func (m Model) handleInputSubmit() (Model, tea.Cmd) {
	switch m.inputMode {
	case InputCreateSink:
		if m.inputValue != "" {
			name := "virtual_sink_" + m.inputValue
			if _, err := m.pulseClient.CreateVirtualSink(name, m.inputValue); err == nil {
				m.inputMode = InputNone
				m.inputValue = ""
				return m, loadDevices(m.pulseClient)
			}
		}
		m.inputMode = InputNone
		m.inputValue = ""

	case InputCreateSource:
		if m.inputValue != "" {
			name := "virtual_source_" + m.inputValue
			if _, err := m.pulseClient.CreateVirtualSource(name, m.inputValue); err == nil {
				m.inputMode = InputNone
				m.inputValue = ""
				return m, loadDevices(m.pulseClient)
			}
		}
		m.inputMode = InputNone
		m.inputValue = ""

	case InputRouteSinkInput:
		if m.cursor < len(m.sinkInputs) && m.routingCursor < len(m.sinks) {
			sinkInput := m.sinkInputs[m.cursor]
			targetSink := m.sinks[m.routingCursor]
			if err := m.pulseClient.MoveSinkInputToSink(sinkInput.Index, targetSink.Index); err == nil {
				m.inputMode = InputNone
				return m, loadDevices(m.pulseClient)
			}
		}
		m.inputMode = InputNone

	case InputRouteSourceOutput:
		if m.cursor < len(m.sourceOutputs) && m.routingCursor < len(m.sources) {
			sourceOutput := m.sourceOutputs[m.cursor]
			targetSource := m.sources[m.routingCursor]
			if err := m.pulseClient.MoveSourceOutputToSource(sourceOutput.Index, targetSource.Index); err == nil {
				m.inputMode = InputNone
				return m, loadDevices(m.pulseClient)
			}
		}
		m.inputMode = InputNone

	case InputCreateLoopback:
		if m.loopbackStep == 0 {
			// First step: select source
			if m.routingCursor < len(m.sources) {
				m.loopbackSource = m.routingCursor
				m.loopbackStep = 1
				m.routingCursor = 0
			}
		} else {
			// Second step: select sink and create loopback
			if m.loopbackSource < len(m.sources) && m.routingCursor < len(m.sinks) {
				source := m.sources[m.loopbackSource]
				sink := m.sinks[m.routingCursor]
				if _, err := m.pulseClient.CreateLoopback(source.Name, sink.Name); err == nil {
					m.message = fmt.Sprintf("Created loopback: %s -> %s", source.Description, sink.Description)
					m.inputMode = InputNone
					return m, clearMessageCmd()
				} else {
					m.message = fmt.Sprintf("Failed to create loopback: %v", err)
					m.inputMode = InputNone
					return m, clearMessageCmd()
				}
			}
			m.inputMode = InputNone
		}

	case InputQuickMix:
		if m.quickMixStep == 0 {
			// Step 0: Name entry
			if m.quickMixName != "" {
				m.quickMixStep = 1
				m.routingCursor = 0
			}
		} else if m.quickMixStep == 1 {
			// Step 1: Source selection (already collected in quickMixSources)
			if len(m.quickMixSources) > 0 {
				m.quickMixStep = 2
				m.routingCursor = 0
			}
		} else {
			// Step 2: Create mix sink and loopbacks
			if m.routingCursor < len(m.sinks) {
				outputSink := m.sinks[m.routingCursor]

				// Validate: Check for potential feedback loop
				// If any selected source is a physical input (non-virtual, non-monitor)
				// and the output is a physical device, warn about feedback
				hasPhysicalInput := false
				for _, srcIdx := range m.quickMixSources {
					if srcIdx < len(m.sources) {
						source := m.sources[srcIdx]
						// Physical input if not virtual and not a monitor (monitors end with .monitor)
						isMonitor := len(source.Name) > 8 && source.Name[len(source.Name)-8:] == ".monitor"
						if !source.IsVirtual && !isMonitor {
							hasPhysicalInput = true
							break
						}
					}
				}

				// If we have physical input and physical output, prevent feedback loop
				if hasPhysicalInput && !outputSink.IsVirtual {
					m.message = "⚠ Cannot route physical mic to physical speakers (feedback loop). Use virtual sink or headphones."
					m.inputMode = InputNone
					return m, clearMessageCmd()
				}

				mixName := "mix_" + m.quickMixName

				// Create the virtual mix sink
				_, err := m.pulseClient.CreateVirtualSink(mixName, m.quickMixName+" Mix")
				if err != nil {
					m.message = fmt.Sprintf("Failed to create mix sink: %v", err)
					m.inputMode = InputNone
					return m, clearMessageCmd()
				}

				// Wait a moment and reload to get the new sink
				return m, tea.Batch(
					loadDevices(m.pulseClient),
					tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg {
						return setupMixLoopbacksMsg{
							mixName:    mixName,
							sourceIdxs: m.quickMixSources,
							outputIdx:  m.routingCursor,
						}
					}),
				)
			}
			m.inputMode = InputNone
		}
	}

	return m, nil
}

// setupMixLoopbacksMsg is sent after creating a mix sink to set up loopbacks
type setupMixLoopbacksMsg struct {
	mixName    string
	sourceIdxs []int
	outputIdx  int
}
