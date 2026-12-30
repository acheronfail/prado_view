package obd

// 53 responses vary by ECU. Accept only exact counted lists or complete
// nonzero pairs as candidates. Never convert an empty Toyota response to
// "no codes", or conflate these with J1979 confirmed/pending codes.
func toyotaCodes(r *DiagnosticRead, frames [][]byte) error {
	var candidates []DiagnosticCode
	seen := map[string]bool{}
	for _, d := range frames {
		if len(d)%2 == 1 {
			if len(d) != int(d[0])*2+1 {
				r.raw("Unrecognised Toyota code count")
				return nil
			}
			d = d[1:]
		}
		if len(d) == 0 {
			r.raw("No code pairs in reply. Fault status unknown")
			return nil
		}
		for len(d) > 0 {
			code := diagnosticCode(d[0], d[1])
			if d[0] == 0 && d[1] == 0 || seen[code.Code] {
				r.raw("Ambiguous code list. Check the raw reply")
				return nil
			}
			seen[code.Code] = true
			code.Candidate = true
			candidates = append(candidates, code)
			d = d[2:]
		}
	}
	r.Codes = candidates
	r.Note = "Candidate Toyota codes. Present or historical status unconfirmed"
	return nil
}
