package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
)

// The separators also match the argument list of a script.
var readsSecret = regexp.MustCompile(
	`secrets['",\s]+versions['",\s]+access` +
		`|\bsops['",\s]+(-d\b|--decrypt\b|decrypt\b|exec-env\b|exec-file\b)` +
		`|\bsecurity['",\s]+find-(generic|internet)-password`)

// hook refuses a Bash call that reads a secret in the clear. Exit code 2 tells
// Claude Code to block the call and to show the message to the agent.
func hook(in io.Reader, out io.Writer) (int, error) {
	var call struct {
		Tool  string `json:"tool_name"`
		Input struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	if err := json.NewDecoder(in).Decode(&call); err != nil {
		return 1, fmt.Errorf("the hook input is not JSON: %w", err)
	}
	if call.Tool != "Bash" || !readsSecret.MatchString(call.Input.Command) {
		return 0, nil
	}
	_, err := fmt.Fprintln(out, "This command reads a secret in the clear, and its output goes into the transcript. "+
		"Use `secrets run NAME=gcp:SECRET/KEY -- CMD` or `secrets pg APP -- psql ...`. "+
		"`secrets keys gcp:SECRET` shows the key names. Run `secrets help` for more. "+
		"To only write this text to a file, use the Write tool.")
	return 2, err
}
