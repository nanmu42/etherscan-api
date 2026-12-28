package etherscan

import (
	"encoding/json"
	"testing"
)

func TestContractSourceUnmarshal(t *testing.T) {
	var source ContractSource
	if err := json.Unmarshal([]byte(`{"OptimizationUsed":"1","Runs":"200","ContractName":"Example"}`), &source); err != nil {
		t.Fatal(err)
	}
	if source.OptimizationUsed != 1 || source.Runs != 200 || source.ContractName != "Example" {
		t.Fatalf("unexpected verified source: %+v", source)
	}

	if err := json.Unmarshal([]byte(`{"OptimizationUsed":"","Runs":"","ABI":"Contract source code not verified"}`), &source); err != nil {
		t.Fatal(err)
	}
	if source.OptimizationUsed != 0 || source.Runs != 0 || source.ABI != "Contract source code not verified" {
		t.Fatalf("unexpected unverified source: %+v", source)
	}

	for _, invalid := range []string{`{"Runs":"oops"}`, `{"OptimizationUsed":"unknown"}`} {
		if err := json.Unmarshal([]byte(invalid), &source); err == nil {
			t.Errorf("expected an error for %s", invalid)
		}
	}
}
