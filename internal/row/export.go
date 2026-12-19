package row

// Export is the public form of a row, as throwline prints it in JSON (rows --json, why --json,
// docs/hints.json). Empty lists are empty arrays, never null.
type Export struct {
	ID     string   `json:"id"`
	Tool   []string `json:"tool"`
	OS     []string `json:"os"`
	Seen   []string `json:"seen"`
	SeenRe []string `json:"seen_re"`
	CmdRe  []string `json:"cmd_re"`
	Cause  string   `json:"cause"`
	Write  string   `json:"write"`
	Ref    []string `json:"ref"`
	Hint   string   `json:"hint"`
}

// Export returns the public form of r.
func (r *Row) Export() Export {
	e := Export{
		ID:     r.ID,
		Tool:   orEmpty(r.Tools),
		OS:     orEmpty(r.OS),
		Seen:   orEmpty(r.Seen),
		SeenRe: []string{},
		CmdRe:  []string{},
		Cause:  r.Cause,
		Write:  r.Write,
		Ref:    orEmpty(r.Refs),
		Hint:   r.Hint(),
	}
	for _, re := range r.SeenRe {
		e.SeenRe = append(e.SeenRe, re.String())
	}
	for _, re := range r.CmdRe {
		e.CmdRe = append(e.CmdRe, re.String())
	}
	return e
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
