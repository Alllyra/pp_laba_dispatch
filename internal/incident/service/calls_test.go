package service

import (
	"strings"
	"testing"

	"sdn/internal/incident/model"
)

func TestCallTemplates(t *testing.T) {
	var levels [4]int
	seen := map[string]bool{}
	for _, c := range model.Calls {
		if seen[c.Title] || len([]rune(c.Text)) > 200 || c.Text == "" {
			t.Fatal(c.Title)
		}
		seen[c.Title] = true
		levels[c.Level]++
		if !strings.Contains(storyPrompt(c), c.Text) {
			t.Fatal(c.Title)
		}
	}
	if levels != [4]int{0, 5, 5, 5} {
		t.Fatal(levels)
	}
}

func TestStoryPrompt(t *testing.T) {
	prompt := storyPrompt(model.Template{Level: 2, Need: [5]int32{1, 2, 3, 4, 5}})
	for _, part := range []string{"Сложность 2 из 3", "бесстрашие — 1", "сила — 2", "мобильность — 3", "харизма — 4", "интеллект — 5"} {
		if !strings.Contains(prompt, part) {
			t.Error(part)
		}
	}
}
