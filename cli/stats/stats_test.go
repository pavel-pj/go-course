package stats

import "testing"

func TestCountLines(t *testing.T) {

	tests := []struct {
		name   string
		text   string
		wanted int
	}{

		{"one row", "строка", 1},
		{"two rows", "Какая То строка\nНовая Строка 3", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			res := CountLines(tt.text)
			if res != tt.wanted {
				t.Errorf("%s. получено: %d, требуется: %d", tt.name, res, tt.wanted)
			}

		})
	}

}

func TestCountWords(t *testing.T) {

	tests := []struct {
		name   string
		text   string
		wanted int
	}{

		{"1 word", "строка", 1},
		{"2 words", "строка Вася", 2},
		{"4 words", "Какая строка\nНовая Строка", 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			res := CountWords(tt.text)
			if res != tt.wanted {
				t.Errorf("%s. получено: %d, требуется: %d", tt.name, res, tt.wanted)
			}

		})
	}

}
