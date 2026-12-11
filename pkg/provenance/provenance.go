// Package provenance provides zero-dependency helpers for rendering and
// validating Goldfish data provenance, trust, and sensitivity hints.
package provenance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	TrustTrusted   = "trusted"
	TrustPeer      = "peer"
	TrustUntrusted = "untrusted"

	SensitivityPublic   = "public"
	SensitivityInternal = "internal"
	SensitivityPrivate  = "private"
)

var (
	trustRank = map[string]int{
		TrustTrusted:   1,
		TrustPeer:      2,
		TrustUntrusted: 3,
	}
	sensitivityRank = map[string]int{
		SensitivityPublic:   1,
		SensitivityInternal: 2,
		SensitivityPrivate:  3,
	}
)

// Hint describes the origin, trust level, and sensitivity class of surfaced data.
type Hint struct {
	Provenance  string `json:"provenance"`
	Trust       string `json:"trust"`
	Sensitivity string `json:"sensitivity"`
	SourceRef   string `json:"source_ref,omitempty"`
}

// Badge formats the hint as a plain, ANSI-free inline or header badge.
func (h Hint) Badge() string {
	return fmt.Sprintf("[provenance=%s trust=%s sensitivity=%s]", h.Provenance, h.Trust, h.Sensitivity)
}

// Validate checks all normative constraints on a Hint.
func Validate(h *Hint) []string {
	var errs []string
	if strings.TrimSpace(h.Provenance) == "" {
		errs = append(errs, "provenance must be a non-empty string")
	}
	if _, ok := trustRank[h.Trust]; !ok {
		errs = append(errs, fmt.Sprintf("invalid trust %q (want trusted|peer|untrusted)", h.Trust))
	}
	if _, ok := sensitivityRank[h.Sensitivity]; !ok {
		errs = append(errs, fmt.Sprintf("invalid sensitivity %q (want public|internal|private)", h.Sensitivity))
	}
	if h.SourceRef != "" && strings.TrimSpace(h.SourceRef) == "" {
		errs = append(errs, "source_ref must be non-empty when present")
	}
	return errs
}

// ParseAndValidate strictly decodes a JSON Hint (disallowing unknown fields)
// and validates its fields.
func ParseAndValidate(raw []byte) (*Hint, []string) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, []string{"empty input; expected JSON DataProvenance hint"}
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	var h Hint
	if err := dec.Decode(&h); err != nil {
		return nil, []string{fmt.Sprintf("decode DataProvenance: %v", err)}
	}
	return &h, Validate(&h)
}

// MostRestrictive folds multiple hints into the strictest trust and sensitivity
// tuple (untrusted > peer > trusted; private > internal > public).
// Provenance preserves the shared value when all hints match, or "mixed" otherwise.
func MostRestrictive(hints ...Hint) Hint {
	if len(hints) == 0 {
		return Hint{}
	}
	out := Hint{
		Provenance:  hints[0].Provenance,
		Trust:       hints[0].Trust,
		Sensitivity: hints[0].Sensitivity,
	}
	for _, h := range hints[1:] {
		if h.Provenance != out.Provenance {
			out.Provenance = "mixed"
		}
		if trustRank[h.Trust] > trustRank[out.Trust] {
			out.Trust = h.Trust
		}
		if sensitivityRank[h.Sensitivity] > sensitivityRank[out.Sensitivity] {
			out.Sensitivity = h.Sensitivity
		}
	}
	return out
}
