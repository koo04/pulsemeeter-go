package tui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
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

		// Reset cursor if it's out of bounds
		if m.cursor >= m.getCurrentListLength() {
			m.cursor = 0
		}
		return m, nil
	}

	return m, nil
}

// handleKeyPress processes keyboard input
func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Check for quit keys first
	if key.Matches(msg, m.keys.Quit) {
		return m, tea.Quit
	}

	// Manual refresh
	if key.Matches(msg, m.keys.Refresh) {
		return m, loadDevices(m.pulseClient)
	} // Navigation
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
		m.currentView = (m.currentView + 1) % 4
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
