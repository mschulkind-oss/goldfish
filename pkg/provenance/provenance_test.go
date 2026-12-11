package provenance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepoExampleValidates(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "data-provenance.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var doc struct {
		Meta  Hint `json:"meta"`
		Items []struct {
			ID          string `json:"id"`
			Provenance  string `json:"provenance"`
			Trust       string `json:"trust"`
			Sensitivity string `json:"sensitivity"`
			SourceRef   string `json:"source_ref,omitempty"`
			Body        string `json:"body"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	if errs := Validate(&doc.Meta); len(errs) > 0 {
		t.Fatalf("meta invalid: %v", errs)
	}
	if len(doc.Items) == 0 {
		t.Fatal("expected non-empty items in example")
	}

	itemHints := make([]Hint, 0, len(doc.Items))
	for _, it := range doc.Items {
		h := Hint{
			Provenance:  it.Provenance,
			Trust:       it.Trust,
			Sensitivity: it.Sensitivity,
			SourceRef:   it.SourceRef,
		}
		if errs := Validate(&h); len(errs) > 0 {
			t.Errorf("item %q invalid: %v", it.ID, errs)
		}
		itemHints = append(itemHints, h)
	}

	folded := MostRestrictive(itemHints...)
	if folded.Trust != doc.Meta.Trust {
		t.Errorf("folded trust = %q, meta.trust = %q", folded.Trust, doc.Meta.Trust)
	}
	if folded.Sensitivity != doc.Meta.Sensitivity {
		t.Errorf("folded sensitivity = %q, meta.sensitivity = %q", folded.Sensitivity, doc.Meta.Sensitivity)
	}
	if folded.Provenance != doc.Meta.Provenance {
		t.Errorf("folded provenance = %q, meta.provenance = %q", folded.Provenance, doc.Meta.Provenance)
	}
}

func TestBadge(t *testing.T) {
	h := Hint{
		Provenance:  "email:inbound",
		Trust:       TrustUntrusted,
		Sensitivity: SensitivityPrivate,
	}
	got := h.Badge()
	want := "[provenance=email:inbound trust=untrusted sensitivity=private]"
	if got != want {
		t.Errorf("Badge() = %q, want %q", got, want)
	}
	if strings.Contains(got, "\x1b") {
		t.Errorf("Badge() contains ANSI escape: %q", got)
	}
}

func TestMostRestrictive(t *testing.T) {
	if got := MostRestrictive(); got != (Hint{}) {
		t.Errorf("MostRestrictive() = %+v, want zero Hint", got)
	}

	same := MostRestrictive(
		Hint{Provenance: "github:issue", Trust: TrustTrusted, Sensitivity: SensitivityPublic},
		Hint{Provenance: "github:issue", Trust: TrustPeer, Sensitivity: SensitivityInternal},
	)
	if same.Provenance != "github:issue" || same.Trust != TrustPeer || same.Sensitivity != SensitivityInternal {
		t.Errorf("same provenance fold = %+v", same)
	}

	mixed := MostRestrictive(
		Hint{Provenance: "human", Trust: TrustTrusted, Sensitivity: SensitivityPublic},
		Hint{Provenance: "flapboard:comment", Trust: TrustPeer, Sensitivity: SensitivityPrivate},
		Hint{Provenance: "github:comment", Trust: TrustUntrusted, Sensitivity: SensitivityInternal},
	)
	if mixed.Provenance != "mixed" || mixed.Trust != TrustUntrusted || mixed.Sensitivity != SensitivityPrivate {
		t.Errorf("mixed fold = %+v", mixed)
	}
}

func TestRejectsInvalidHints(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		wantSub string
	}{
		{
			name:    "empty provenance",
			payload: `{"provenance":"  ","trust":"trusted","sensitivity":"public"}`,
			wantSub: "provenance must be a non-empty string",
		},
		{
			name:    "invalid trust",
			payload: `{"provenance":"human","trust":"admin","sensitivity":"public"}`,
			wantSub: "invalid trust",
		},
		{
			name:    "invalid sensitivity",
			payload: `{"provenance":"human","trust":"trusted","sensitivity":"secret"}`,
			wantSub: "invalid sensitivity",
		},
		{
			name:    "unknown field",
			payload: `{"provenance":"human","trust":"trusted","sensitivity":"public","extra":1}`,
			wantSub: "unknown field",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := ParseAndValidate([]byte(tc.payload))
			if len(errs) == 0 {
				t.Fatalf("expected error containing %q, got none", tc.wantSub)
			}
			joined := strings.Join(errs, "; ")
			if !strings.Contains(joined, tc.wantSub) {
				t.Errorf("errors %q do not contain %q", joined, tc.wantSub)
			}
		})
	}
}
