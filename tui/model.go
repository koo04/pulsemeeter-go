package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/koo04/pulsemeeter-go/models"
)

// ViewMode represents which section of the UI is currently active
type ViewMode int

const (
	ViewSinks ViewMode = iota
	ViewSources
	ViewSinkInputs
	ViewSourceOutputs
	ViewLoopbacks
)

// InputMode represents what kind of input the user is providing
type InputMode int

const (
	InputNone InputMode = iota
	InputCreateSink
	InputCreateSource
	InputRouteSinkInput
	InputRouteSourceOutput
	InputCreateLoopback
	InputQuickMix
)

// Model represents the application state
type Model struct {
	pulseClient *models.PulseClient

	// Device lists
	sinks         []models.Sink
	sources       []models.Source
	sinkInputs    []models.SinkInput
	sourceOutputs []models.SourceOutput
	loopbacks     []models.Loopback

	// UI state
	currentView ViewMode
	cursor      int // Currently selected item in the current view
	err         error
	message     string // Temporary message shown at bottom

	// Input mode
	inputMode  InputMode
	inputValue string

	// Routing state
	routingCursor int // For selecting destination when routing

	// Loopback state
	loopbackStep   int // 0 = select source, 1 = select sink
	loopbackSource int // Selected source index for loopback

	// Quick Mix state
	quickMixStep    int    // 0 = name, 1 = select sources, 2 = select output
	quickMixName    string // Name for the mix sink
	quickMixSources []int  // Selected source indices to mix
	quickMixOutput  int    // Selected output sink index
	mixSelecting    bool   // Whether currently selecting sources

	// Terminal dimensions
	width  int
	height int

	// Key bindings
	keys keyMap
}

// keyMap defines keyboard shortcuts
type keyMap struct {
	Up       key.Binding
	Down     key.Binding
	Left     key.Binding
	Right    key.Binding
	Tab      key.Binding
	Mute     key.Binding
	Refresh  key.Binding
	Create   key.Binding
	Delete   key.Binding
	Route    key.Binding
	Loopback key.Binding
	QuickMix key.Binding
	Help     key.Binding
	Quit     key.Binding
	Enter    key.Binding
	Esc      key.Binding
}

// Default key bindings
func defaultKeyMap() keyMap {
	return keyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "move up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "move down"),
		),
		Left: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "decrease volume"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "increase volume"),
		),
		Tab: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "switch section"),
		),
		Mute: key.NewBinding(
			key.WithKeys("m"),
			key.WithHelp("m", "toggle mute"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		Create: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "create virtual"),
		),
		Delete: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "delete virtual"),
		),
		Route: key.NewBinding(
			key.WithKeys("enter", " "),
			key.WithHelp("enter", "route app"),
		),
		Loopback: key.NewBinding(
			key.WithKeys("l"),
			key.WithHelp("l", "create loopback"),
		),
		QuickMix: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "quick mix"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
		),
		Esc: key.NewBinding(
			key.WithKeys("esc"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
	}
}

// NewModel creates a new TUI model
func NewModel(pulseClient *models.PulseClient) Model {
	return Model{
		pulseClient: pulseClient,
		currentView: ViewSinks,
		cursor:      0,
		keys:        defaultKeyMap(),
	}
}

// Init initializes the model (required by Bubbletea)
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		loadDevices(m.pulseClient),
		tea.EnterAltScreen,
		tickCmd(),
	)
}

// Message types for async operations
type refreshDevicesMsg struct{}
type tickMsg time.Time

type devicesLoadedMsg struct {
	sinks         []models.Sink
	sources       []models.Source
	sinkInputs    []models.SinkInput
	sourceOutputs []models.SourceOutput
	loopbacks     []models.Loopback
	err           error
}

// tickCmd returns a command that waits for the next tick
func tickCmd() tea.Cmd {
	return tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// loadDevices is a command that fetches all devices
func loadDevices(pc *models.PulseClient) tea.Cmd {
	return func() tea.Msg {
		sinks, err1 := pc.ListSinks()
		if err1 != nil {
			return devicesLoadedMsg{err: err1}
		}

		sources, err2 := pc.ListSources()
		if err2 != nil {
			return devicesLoadedMsg{err: err2}
		}

		sinkInputs, err3 := pc.ListSinkInputs()
		if err3 != nil {
			return devicesLoadedMsg{err: err3}
		}

		sourceOutputs, err4 := pc.ListSourceOutputs()
		if err4 != nil {
			return devicesLoadedMsg{err: err4}
		}

		loopbacks, err5 := pc.ListLoopbacks()
		if err5 != nil {
			return devicesLoadedMsg{err: err5}
		}

		return devicesLoadedMsg{
			sinks:         sinks,
			sources:       sources,
			sinkInputs:    sinkInputs,
			sourceOutputs: sourceOutputs,
			loopbacks:     loopbacks,
		}
	}
}

// clearMessageMsg is sent to clear temporary messages
type clearMessageMsg struct{}

// clearMessageCmd returns a command that clears the message after a delay
func clearMessageCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return clearMessageMsg{}
	})
}

// getCurrentListLength returns the length of the currently active list
func (m Model) getCurrentListLength() int {
	switch m.currentView {
	case ViewSinks:
		return len(m.sinks)
	case ViewSources:
		return len(m.sources)
	case ViewSinkInputs:
		return len(m.sinkInputs)
	case ViewSourceOutputs:
		return len(m.sourceOutputs)
	case ViewLoopbacks:
		return len(m.loopbacks)
	}
	return 0
}
