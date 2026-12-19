package hook

import "strings"

// status is the state of every agent adapter but plain. Change it per agent only after a run on a
// real install of that agent.
const status = "written from the vendor's documentation, read 2026-12-19; not yet run on a real install"

const docsURL = "https://github.com/ravistakumar/throwline/blob/main/docs/agents.md"

// setupInfo is what Setup prints for one agent.
type setupInfo struct {
	name    string // the adapter name, as in "throwline hook NAME"
	agent   string // the agent, as its vendor names it
	event   string // the event the hook listens on and where the hint goes back
	where   string // the file the config belongs in
	config  string // the config, exactly as it should be in that file
	notes   string // anything else the user must know; may be empty
	payload string // a sample payload for the check by hand, on one line
}

// setupText lays out s the same way for every agent. The config is printed as it is, not
// indented, so that it can be copied into the file unchanged.
func setupText(s setupInfo) string {
	var b strings.Builder
	b.WriteString(s.name + ": " + s.agent + ". Event " + s.event + ".\n\n")
	b.WriteString(s.where + "\n\n")
	b.WriteString(s.config + "\n")
	b.WriteString("The command checks for throwline first: without it on PATH, the hook does nothing,\n")
	b.WriteString("quietly and with status 0.\n\n")
	if s.notes != "" {
		b.WriteString(s.notes + "\n\n")
	}
	b.WriteString("Check it by hand; this prints one line of JSON with a hint in it:\n\n")
	b.WriteString("    printf '%s\\n' '" + s.payload + "' | throwline hook " + s.name + "\n\n")
	b.WriteString("Then ask the agent to run git status in a folder that is not a git repository, and look\n")
	b.WriteString("for a line that starts with \"hint:\" next to the error.\n\n")
	b.WriteString("Status: " + status + ".\n")
	b.WriteString("More: " + docsURL + "\n\n")
	b.WriteString("Nothing was edited.\n")
	return b.String()
}
