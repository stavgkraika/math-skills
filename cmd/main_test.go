package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMain(t *testing.T) {
	testFile := "test_data.txt"
	content := "10\n20\n30\n40\n50\n"
	
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(testFile)

	cmd := exec.Command("go", "run", "main.go", testFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to run program: %v\n%s", err, output)
	}

	result := string(output)
	expected := []string{"Average: 30", "Median: 30", "Variance: 200", "Standard Deviation: 14"}
	
	for _, exp := range expected {
		if !strings.Contains(result, exp) {
			t.Errorf("Expected output to contain %q, got:\n%s", exp, result)
		}
	}
}
