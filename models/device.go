package models

// Sink represents a PulseAudio output device (speakers, headphones, virtual outputs)
type Sink struct {
	Index       uint32
	Name        string
	Description string
	Volume      float32 // 0.0 to 1.0
	Muted       bool
	IsVirtual   bool   // True if this is a module we created
	ModuleIndex uint32 // Used for deleting virtual devices
}

// Source represents a PulseAudio input device (microphones, virtual inputs)
type Source struct {
	Index       uint32
	Name        string
	Description string
	Volume      float32 // 0.0 to 1.0
	Muted       bool
	IsVirtual   bool
	ModuleIndex uint32
}

// SinkInput represents an application outputting audio (playing sound)
type SinkInput struct {
	Index     uint32
	Name      string
	AppName   string
	SinkIndex uint32 // Which sink it's currently connected to
	Volume    float32
	Muted     bool
}

// SourceOutput represents an application recording audio
type SourceOutput struct {
	Index       uint32
	Name        string
	AppName     string
	SourceIndex uint32 // Which source it's currently connected to
	Volume      float32
	Muted       bool
}

// Loopback represents an active loopback module
type Loopback struct {
	ModuleIndex uint32
	SourceName  string
	SinkName    string
	Description string // Human-readable description
}
