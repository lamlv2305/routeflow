package model

import (
	"encoding/json"
	"os"
)

// WriteJSON writes out as indented JSON. Map keys are sorted by encoding/json.
func WriteJSON(path string, out *Output) error {
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
