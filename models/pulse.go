package models

import (
	"fmt"

	"github.com/jfreymuth/pulse"
	"github.com/jfreymuth/pulse/proto"
)

// PulseClient wraps the PulseAudio client and provides high-level operations
type PulseClient struct {
	client *pulse.Client
}

// NewPulseClient creates and connects to PulseAudio server
func NewPulseClient() (*PulseClient, error) {
	client, err := pulse.NewClient()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PulseAudio: %w", err)
	}

	return &PulseClient{
		client: client,
	}, nil
}

// Close closes the connection to PulseAudio
func (pc *PulseClient) Close() {
	if pc.client != nil {
		pc.client.Close()
	}
}

// ListSinks retrieves all output devices
func (pc *PulseClient) ListSinks() ([]Sink, error) {
	var sinks []Sink

	var reply proto.GetSinkInfoListReply
	err := pc.client.RawRequest(&proto.GetSinkInfoList{}, &reply)
	if err != nil {
		return nil, fmt.Errorf("failed to list sinks: %w", err)
	}

	for _, s := range reply {
		// Calculate average volume (PulseAudio uses per-channel volumes)
		var avgVolume float32
		if len(s.ChannelVolumes) > 0 {
			var sum uint32
			for _, v := range s.ChannelVolumes {
				sum += v
			}
			// PulseAudio normal volume is 65536 (0x10000)
			avgVolume = float32(sum) / float32(len(s.ChannelVolumes)) / 65536.0
		}

		// Try to get a better description from properties
		description := s.Device
		if desc, ok := s.Properties["device.description"]; ok {
			description = string(desc)
		}

		// Detect if this is a virtual device (null sink)
		// Works with both PulseAudio and PipeWire
		// Check multiple indicators:
		// 1. Driver is module-null-sink.c (PulseAudio)
		// 2. Sink name starts with virtual_sink_ or mix_ (our created devices)
		// 3. device.class is "abstract" or empty (virtual devices)
		// 4. ModuleIndex is not 4294967295 (max uint32, indicating system device)
		isVirtual := s.Driver == "module-null-sink.c"
		if !isVirtual {
			// Check if this is a virtual device by name (our convention)
			if len(s.SinkName) >= 13 && s.SinkName[:13] == "virtual_sink_" {
				isVirtual = true
			}
			// Also check for mix sinks created by Quick Mix
			if !isVirtual && len(s.SinkName) >= 4 && s.SinkName[:4] == "mix_" {
				isVirtual = true
			}
		}
		if !isVirtual {
			// Check if device.class indicates it's virtual
			if deviceClass, ok := s.Properties["device.class"]; ok {
				dc := string(deviceClass)
				// PipeWire virtual devices often have empty device.class or "abstract"
				isVirtual = dc == "abstract" || (dc == "" && s.ModuleIndex != 4294967295)
			}
		}

		sink := Sink{
			Index:       s.SinkIndex,
			Name:        s.SinkName,
			Description: description,
			Volume:      avgVolume,
			Muted:       s.Mute,
			IsVirtual:   isVirtual,
			ModuleIndex: s.ModuleIndex,
		}
		sinks = append(sinks, sink)
	}

	return sinks, nil
}

// ListSources retrieves all input devices
func (pc *PulseClient) ListSources() ([]Source, error) {
	var sources []Source

	var reply proto.GetSourceInfoListReply
	err := pc.client.RawRequest(&proto.GetSourceInfoList{}, &reply)
	if err != nil {
		return nil, fmt.Errorf("failed to list sources: %w", err)
	}

	for _, s := range reply {
		// Calculate average volume
		var avgVolume float32
		if len(s.ChannelVolumes) > 0 {
			var sum uint32
			for _, v := range s.ChannelVolumes {
				sum += v
			}
			avgVolume = float32(sum) / float32(len(s.ChannelVolumes)) / 65536.0
		}

		// Try to get a better description from properties
		description := s.Device
		if desc, ok := s.Properties["device.description"]; ok {
			description = string(desc)
		}

		// Check if this is a monitor source (name ends with .monitor)
		isMonitor := len(s.SourceName) > 8 && s.SourceName[len(s.SourceName)-8:] == ".monitor"
		if isMonitor {
			// If it's a monitor of one of our virtual sinks, improve the description
			// Remove .monitor suffix to get the sink name
			sinkName := s.SourceName[:len(s.SourceName)-8]

			// Check if this is a virtual sink we created
			if (len(sinkName) >= 13 && sinkName[:13] == "virtual_sink_") || (len(sinkName) >= 4 && sinkName[:4] == "mix_") {
				// Append "Monitor" to the description if not already there
				if len(description) < 8 || description[len(description)-7:] != "Monitor" {
					description = description + " Monitor"
				}
			}
		}

		// Detect if this is a virtual device (monitor source from null sink)
		// Works with both PulseAudio and PipeWire
		// Check multiple indicators:
		// 1. Driver is module-null-sink.c (PulseAudio)
		// 2. Source name starts with virtual_source_ or mix_ (our created devices)
		// 3. device.class is "abstract" or empty (virtual devices)
		// 4. ModuleIndex is not 4294967295 (max uint32, indicating system device)
		isVirtual := s.Driver == "module-null-sink.c"
		if !isVirtual {
			// Check if this is a virtual device by name (our convention)
			if len(s.SourceName) >= 15 && s.SourceName[:15] == "virtual_source_" {
				isVirtual = true
			}
			// Also check for mix sources (monitors) created by Quick Mix
			if !isVirtual && len(s.SourceName) >= 4 && s.SourceName[:4] == "mix_" {
				isVirtual = true
			}
			// Also check for remapped sources (end with _remap)
			if !isVirtual && len(s.SourceName) >= 6 && s.SourceName[len(s.SourceName)-6:] == "_remap" {
				isVirtual = true
			}
		}
		if !isVirtual {
			// Check if device.class indicates it's virtual
			if deviceClass, ok := s.Properties["device.class"]; ok {
				dc := string(deviceClass)
				isVirtual = dc == "abstract" || (dc == "" && s.ModuleIndex != 4294967295)
			}
		}

		source := Source{
			Index:       s.SourceIndex,
			Name:        s.SourceName,
			Description: description,
			Volume:      avgVolume,
			Muted:       s.Mute,
			IsVirtual:   isVirtual,
			ModuleIndex: s.ModuleIndex,
		}
		sources = append(sources, source)
	}

	return sources, nil
}

// ListSinkInputs retrieves all applications currently playing audio
func (pc *PulseClient) ListSinkInputs() ([]SinkInput, error) {
	var inputs []SinkInput

	var reply proto.GetSinkInputInfoListReply
	err := pc.client.RawRequest(&proto.GetSinkInputInfoList{}, &reply)
	if err != nil {
		return nil, fmt.Errorf("failed to list sink inputs: %w", err)
	}

	for _, si := range reply {
		// Calculate average volume
		var avgVolume float32
		if len(si.ChannelVolumes) > 0 {
			var sum uint32
			for _, v := range si.ChannelVolumes {
				sum += v
			}
			avgVolume = float32(sum) / float32(len(si.ChannelVolumes)) / 65536.0
		}

		// Extract application name from properties
		appName := "Unknown"
		if name, ok := si.Properties["application.name"]; ok {
			appName = string(name)
		}

		// Get a descriptive name
		name := appName
		if mediaName, ok := si.Properties["media.name"]; ok {
			name = string(mediaName)
		}

		input := SinkInput{
			Index:     si.SinkInputIndex,
			Name:      name,
			AppName:   appName,
			SinkIndex: si.SinkIndex,
			Volume:    avgVolume,
			Muted:     si.Muted,
		}
		inputs = append(inputs, input)
	}

	return inputs, nil
}

// ListSourceOutputs retrieves all applications currently recording audio
func (pc *PulseClient) ListSourceOutputs() ([]SourceOutput, error) {
	var outputs []SourceOutput

	var reply proto.GetSourceOutputInfoListReply
	err := pc.client.RawRequest(&proto.GetSourceOutputInfoList{}, &reply)
	if err != nil {
		return nil, fmt.Errorf("failed to list source outputs: %w", err)
	}

	for _, so := range reply {
		// Calculate average volume
		var avgVolume float32
		if len(so.ChannelVolumes) > 0 {
			var sum uint32
			for _, v := range so.ChannelVolumes {
				sum += v
			}
			avgVolume = float32(sum) / float32(len(so.ChannelVolumes)) / 65536.0
		}

		// Extract application name
		appName := "Unknown"
		if name, ok := so.Properties["application.name"]; ok {
			appName = string(name)
		}

		// Get a descriptive name
		name := appName
		if mediaName, ok := so.Properties["media.name"]; ok {
			name = string(mediaName)
		}

		output := SourceOutput{
			Index:       so.SourceOutpuIndex, // Note: typo in library (missing 't')
			Name:        name,
			AppName:     appName,
			SourceIndex: so.SourceIndex,
			Volume:      avgVolume,
			Muted:       so.Muted,
		}
		outputs = append(outputs, output)
	}

	return outputs, nil
}

// SetSinkVolume sets the volume for a sink (output device)
func (pc *PulseClient) SetSinkVolume(sinkIndex uint32, volume float32) error {
	// Get current sink info to preserve channel count
	var getReply proto.GetSinkInfoReply
	err := pc.client.RawRequest(&proto.GetSinkInfo{SinkIndex: sinkIndex}, &getReply)
	if err != nil {
		return fmt.Errorf("failed to get sink info: %w", err)
	}

	// Convert volume (0.0-1.5) to PulseAudio format (0-98304 for 150%)
	pulseVolume := uint32(volume * 65536.0)

	// Create channel volumes with same value for all channels
	channelVolumes := make(proto.ChannelVolumes, len(getReply.ChannelVolumes))
	for i := range channelVolumes {
		channelVolumes[i] = pulseVolume
	}

	// Send the volume change
	err = pc.client.RawRequest(&proto.SetSinkVolume{
		SinkIndex:      sinkIndex,
		ChannelVolumes: channelVolumes,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to set sink volume: %w", err)
	}

	return nil
}

// SetSinkMute sets the mute state for a sink
func (pc *PulseClient) SetSinkMute(sinkIndex uint32, muted bool) error {
	err := pc.client.RawRequest(&proto.SetSinkMute{
		SinkIndex: sinkIndex,
		Mute:      muted,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to set sink mute: %w", err)
	}

	return nil
}

// SetSourceVolume sets the volume for a source (input device)
func (pc *PulseClient) SetSourceVolume(sourceIndex uint32, volume float32) error {
	// Get current source info to preserve channel count
	var getReply proto.GetSourceInfoReply
	err := pc.client.RawRequest(&proto.GetSourceInfo{SourceIndex: sourceIndex}, &getReply)
	if err != nil {
		return fmt.Errorf("failed to get source info: %w", err)
	}

	pulseVolume := uint32(volume * 65536.0)

	channelVolumes := make(proto.ChannelVolumes, len(getReply.ChannelVolumes))
	for i := range channelVolumes {
		channelVolumes[i] = pulseVolume
	}

	err = pc.client.RawRequest(&proto.SetSourceVolume{
		SourceIndex:    sourceIndex,
		ChannelVolumes: channelVolumes,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to set source volume: %w", err)
	}

	return nil
}

// SetSourceMute sets the mute state for a source
func (pc *PulseClient) SetSourceMute(sourceIndex uint32, muted bool) error {
	err := pc.client.RawRequest(&proto.SetSourceMute{
		SourceIndex: sourceIndex,
		Mute:        muted,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to set source mute: %w", err)
	}

	return nil
}

// SetSinkInputVolume sets the volume for a sink input (application playing audio)
func (pc *PulseClient) SetSinkInputVolume(sinkInputIndex uint32, volume float32) error {
	// Get current sink input info to preserve channel count
	var getReply proto.GetSinkInputInfoReply
	err := pc.client.RawRequest(&proto.GetSinkInputInfo{SinkInputIndex: sinkInputIndex}, &getReply)
	if err != nil {
		return fmt.Errorf("failed to get sink input info: %w", err)
	}

	pulseVolume := uint32(volume * 65536.0)

	channelVolumes := make(proto.ChannelVolumes, len(getReply.ChannelVolumes))
	for i := range channelVolumes {
		channelVolumes[i] = pulseVolume
	}

	err = pc.client.RawRequest(&proto.SetSinkInputVolume{
		SinkInputIndex: sinkInputIndex,
		ChannelVolumes: channelVolumes,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to set sink input volume: %w", err)
	}

	return nil
}

// SetSinkInputMute sets the mute state for a sink input
func (pc *PulseClient) SetSinkInputMute(sinkInputIndex uint32, muted bool) error {
	err := pc.client.RawRequest(&proto.SetSinkInputMute{
		SinkInputIndex: sinkInputIndex,
		Mute:           muted,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to set sink input mute: %w", err)
	}

	return nil
}

// SetSourceOutputVolume sets the volume for a source output (application recording audio)
func (pc *PulseClient) SetSourceOutputVolume(sourceOutputIndex uint32, volume float32) error {
	// Get current source output info to preserve channel count
	var getReply proto.GetSourceOutputInfoReply
	err := pc.client.RawRequest(&proto.GetSourceOutputInfo{SourceOutpuIndex: sourceOutputIndex}, &getReply)
	if err != nil {
		return fmt.Errorf("failed to get source output info: %w", err)
	}

	pulseVolume := uint32(volume * 65536.0)

	channelVolumes := make(proto.ChannelVolumes, len(getReply.ChannelVolumes))
	for i := range channelVolumes {
		channelVolumes[i] = pulseVolume
	}

	err = pc.client.RawRequest(&proto.SetSourceOutputVolume{
		SourceOutputIndex: sourceOutputIndex,
		ChannelVolumes:    channelVolumes,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to set source output volume: %w", err)
	}

	return nil
}

// SetSourceOutputMute sets the mute state for a source output
func (pc *PulseClient) SetSourceOutputMute(sourceOutputIndex uint32, muted bool) error {
	err := pc.client.RawRequest(&proto.SetSourceOutputMute{
		SourceOutputIndex: sourceOutputIndex,
		Mute:              muted,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to set source output mute: %w", err)
	}

	return nil
}

// CreateVirtualSink creates a null sink (virtual output device)
func (pc *PulseClient) CreateVirtualSink(name string, description string) (uint32, error) {
	// Create the null sink - its monitor will automatically be available
	args := fmt.Sprintf("sink_name=%s sink_properties=device.description=\"%s\"", name, description)

	var reply proto.LoadModuleReply
	err := pc.client.RawRequest(&proto.LoadModule{
		Name: "module-null-sink",
		Args: args,
	}, &reply)

	if err != nil {
		return 0, fmt.Errorf("failed to create virtual sink: %w", err)
	}

	// Return the sink's module index
	// The monitor source is automatically created by PipeWire
	return reply.ModuleIndex, nil
}

// CreateVirtualSource creates a virtual source (virtual input device)
func (pc *PulseClient) CreateVirtualSource(name string, description string) (uint32, error) {
	// First create a null sink, then use its monitor as the source
	args := fmt.Sprintf("source_name=%s source_properties=device.description=\"%s\"", name, description)

	var reply proto.LoadModuleReply
	err := pc.client.RawRequest(&proto.LoadModule{
		Name: "module-null-sink",
		Args: args,
	}, &reply)

	if err != nil {
		return 0, fmt.Errorf("failed to create virtual source: %w", err)
	}

	return reply.ModuleIndex, nil
}

// CreateRemappedSource creates a virtual source from a monitor that applications can use
// Instead of module-remap-source, we use module-null-sink which creates a proper source
func (pc *PulseClient) CreateRemappedSource(masterSource string, name string, description string) (uint32, error) {
	// Create a null sink whose monitor will be the capturable source
	// Then we'll need to loop the original monitor to this sink
	args := fmt.Sprintf("sink_name=%s_capture sink_properties=device.description=\"%s\"",
		name, description)

	var reply proto.LoadModuleReply
	err := pc.client.RawRequest(&proto.LoadModule{
		Name: "module-null-sink",
		Args: args,
	}, &reply)

	if err != nil {
		return 0, fmt.Errorf("failed to create capture sink: %w", err)
	}

	sinkModuleIndex := reply.ModuleIndex

	// Create a loopback from the master source to this capture sink
	// This makes the audio flow through the sink so its monitor captures it
	captureSinkName := name + "_capture"
	_, err = pc.CreateLoopback(masterSource, captureSinkName)
	if err != nil {
		// Clean up the sink if loopback fails
		pc.DeleteVirtualDevice(sinkModuleIndex)
		return 0, fmt.Errorf("failed to create capture loopback: %w", err)
	}

	return sinkModuleIndex, nil
}

// DeleteVirtualDevice removes a virtual device by unloading its module
func (pc *PulseClient) DeleteVirtualDevice(moduleIndex uint32) error {
	err := pc.client.RawRequest(&proto.UnloadModule{
		ModuleIndex: moduleIndex,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to delete virtual device: %w", err)
	}

	return nil
}

// CreateLoopback creates a loopback from a source to a sink
// This allows you to hear audio from a virtual sink on a physical output
func (pc *PulseClient) CreateLoopback(sourceName string, sinkName string) (uint32, error) {
	args := fmt.Sprintf("source=%s sink=%s", sourceName, sinkName)

	var reply proto.LoadModuleReply
	err := pc.client.RawRequest(&proto.LoadModule{
		Name: "module-loopback",
		Args: args,
	}, &reply)

	if err != nil {
		return 0, fmt.Errorf("failed to create loopback: %w", err)
	}

	return reply.ModuleIndex, nil
}

// MoveSinkInputToSink moves an application's audio output to a different sink
func (pc *PulseClient) MoveSinkInputToSink(sinkInputIndex uint32, sinkIndex uint32) error {
	err := pc.client.RawRequest(&proto.MoveSinkInput{
		SinkInputIndex: sinkInputIndex,
		DeviceIndex:    sinkIndex,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to move sink input: %w", err)
	}

	return nil
}

// MoveSourceOutputToSource moves an application's audio input to a different source
func (pc *PulseClient) MoveSourceOutputToSource(sourceOutputIndex uint32, sourceIndex uint32) error {
	err := pc.client.RawRequest(&proto.MoveSourceOutput{
		SourceOutputIndex: sourceOutputIndex,
		DeviceIndex:       sourceIndex,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to move source output: %w", err)
	}

	return nil
}

// ListLoopbacks retrieves all active loopback modules
func (pc *PulseClient) ListLoopbacks() ([]Loopback, error) {
	var loopbacks []Loopback

	var modulesReply proto.GetModuleInfoListReply
	err := pc.client.RawRequest(&proto.GetModuleInfoList{}, &modulesReply)
	if err != nil {
		return nil, fmt.Errorf("failed to list modules: %w", err)
	}

	// Find all module-loopback modules
	for _, m := range modulesReply {
		if m.ModuleName == "module-loopback" {
			// We can't easily parse module arguments without additional info
			// So we'll just show the module index for identification
			description := fmt.Sprintf("Loopback #%d", m.ModuleIndex)

			loopback := Loopback{
				ModuleIndex: m.ModuleIndex,
				SourceName:  "",
				SinkName:    "",
				Description: description,
			}
			loopbacks = append(loopbacks, loopback)
		}
	}

	return loopbacks, nil
}

// Helper function to find argument key in module args
func findArgValue(args, key string) int {
	for i := 0; i < len(args)-len(key); i++ {
		if args[i:i+len(key)] == key {
			return i + len(key)
		}
	}
	return -1
}

// Helper function to extract value from module args (until space or end)
func extractValue(args string) string {
	result := ""
	for i := 0; i < len(args); i++ {
		if args[i] == ' ' {
			break
		}
		result += string(args[i])
	}
	return result
}

// GetModuleInfo retrieves information about loaded modules to identify virtual devices
func (pc *PulseClient) GetModuleInfo(moduleIndex uint32) (*proto.GetModuleInfoReply, error) {
	var reply proto.GetModuleInfoReply
	err := pc.client.RawRequest(&proto.GetModuleInfo{
		ModuleIndex: moduleIndex,
	}, &reply)

	if err != nil {
		return nil, fmt.Errorf("failed to get module info: %w", err)
	}

	return &reply, nil
}
