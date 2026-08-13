package policy

import "fmt"

// Explain formats a Decision for operators and agents.
func Explain(d Decision) string {
	if d.Accept {
		return "ACCEPT: " + d.Explain
	}
	msg := fmt.Sprintf("REJECT %s: %s", d.Code, d.Explain)
	if d.Remedy != "" {
		msg += " Remedy: " + d.Remedy
	}
	return msg
}
