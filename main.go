package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/koo04/pulsemeeter-go/models"
	"github.com/koo04/pulsemeeter-go/tui"
)

func main() {
	// Connect to PulseAudio
	client, err := models.NewPulseClient()
	if err != nil {
		log.Fatalf("Failed to connect to PulseAudio: %v", err)
	}
	defer client.Close()

	// Create TUI model
	model := tui.NewModel(client)

	// Start the TUI program
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
