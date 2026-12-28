package threads

import (
	"encoding/json"
	"reflect"
)

// InvestigateInputs is what an investigation needs to start.
type InvestigateInputs struct {
	Repo   string `json:"repo" pattern:"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$" maxLength:"140" doc:"The GitHub repository the question is about, as owner/name"`
	Prompt string `json:"prompt" minLength:"1" maxLength:"4000" doc:"The user's question"`
}

// Investigate answers a question about one repository.
func Investigate() Kind {
	return Kind{
		Name:   "investigate",
		Inputs: reflect.TypeFor[InvestigateInputs](),
		Title: func(raw json.RawMessage) string {
			var in InvestigateInputs
			json.Unmarshal(raw, &in) // already validated
			// shortcut: the prompt's first 80 characters; have a model write titles when threads are listed.
			if r := []rune(in.Prompt); len(r) > 80 {
				return string(r[:80]) + "…"
			}
			return in.Prompt
		},
	}
}
