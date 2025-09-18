package main

import "testing"


func TestCleanInput(t *testing.T) {

	cases := []struct {
		input string
		expected []string
	}{
		{
			input: "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input: "hello!world,",
			expected: []string{"hello", "world"},
		},
		{
			input: "HELLO WORLD",
			expected: []string{"hello", "world"},
		},
		{
			input: " !  HeLLo, &  wOrlD??    ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		output := cleanInput(c.input)

		if len(output) != len(c.expected) {
			t.Errorf("Fail: unexpected array length. A: %v, E: %v", len(output), len(c.expected))
		}

		for i := range output {
			if output[i] != c.expected[i] {
				t.Errorf("Fail: %v does not match expected value %v", output[i], c.expected[i])
			}
		}
	}
}

// func TestCommandMap(t *testing.T) {}
// func TestCommandMapB(t *testing.T) {}

