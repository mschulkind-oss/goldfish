package schema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoldenFixtureValidates(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "examples", "cli-schema-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc Document
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		t.Fatalf("decode golden fixture: %v", err)
	}
	if errs := doc.Validate(); len(errs) > 0 {
		t.Fatalf("golden fixture failed validation: %v", errs)
	}
}

func TestWriteJSONAndValidation(t *testing.T) {
	doc := Document{
		Name:    "mycli",
		Version: "0.1.0",
		Commands: []Command{
			{
				Name:  "status",
				Short: "Show current status",
				Flags: []Flag{{Name: "json", Type: "bool", Default: "false"}},
			},
		},
	}
	var buf bytes.Buffer
	if err := doc.WriteJSON(&buf); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}
	var roundTrip Document
	if err := json.Unmarshal(buf.Bytes(), &roundTrip); err != nil {
		t.Fatalf("unmarshal WriteJSON output: %v", err)
	}
	if roundTrip.SchemaVersion != 1 || roundTrip.Name != "mycli" {
		t.Errorf("unexpected round-trip: %+v", roundTrip)
	}

	bad := Document{SchemaVersion: 2, Name: "", Version: ""}
	errs := bad.Validate()
	joined := strings.Join(errs, "; ")
	for _, want := range []string{"schemaVersion must be 1", "name must be", "version must be"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected %q in %q", want, joined)
		}
	}
}
