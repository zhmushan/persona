package extwire

import "encoding/json"

// ExtensionDataSnapshot is a host-owned view of one installed extension for an explicit migration. State is the raw
// contents of a caller-named data file and is populated only when requested; Config is the saved extension settings.
type ExtensionDataSnapshot struct {
	StorageKey string
	Version    string
	Enabled    bool
	Config     json.RawMessage
	State      json.RawMessage
}
