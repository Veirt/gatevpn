package nm

import "strings"

type CommandError struct {
	Operation string
	Stdout    string
	Stderr    string
	Err       error
}

func (e CommandError) Error() string {
	parts := []string{e.Operation + " failed"}
	if strings.TrimSpace(e.Stderr) != "" {
		parts = append(parts, strings.TrimSpace(e.Stderr))
	} else if strings.TrimSpace(e.Stdout) != "" {
		parts = append(parts, strings.TrimSpace(e.Stdout))
	}

	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}

	return strings.Join(parts, ": ")
}
