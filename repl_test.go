package main

import "testing"
func TestCleanInput(t *testing.T) {
    cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input: "",
			expected: []string{},
		}, 
		{
			input: " HelLo World TEST",
			expected: []string{"hello", "world", "test"},
		},
		{
			input: "hi",
			expected: []string{"hi"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Expected %d words, got %d", len(c.expected), len(actual))
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Expected %q, got %q", expectedWord, word)
			}
		}
	}
}