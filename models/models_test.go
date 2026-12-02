package models

import (
	"encoding/json"
	"testing"
)

func TestCompanyHeaderDecodesIsRoot(t *testing.T) {
	var header CompanyHeader
	if err := json.Unmarshal([]byte(`{"id":"company-id","name":"Root company","isRoot":true}`), &header); err != nil {
		t.Fatal(err)
	}

	if header.IsRoot == nil || !*header.IsRoot {
		t.Fatalf("IsRoot = %v, want true", header.IsRoot)
	}
}
