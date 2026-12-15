package incident

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type generator struct{ url, key, model string }

func storyPrompt(t Template) string {
	return fmt.Sprintf(`Напиши по-русски один звонок очевидца или пострадавшего в городскую службу супергероев. Говори от первого лица. Что случилось, что мешает и какая помощь нужна? Дай одну живую деталь.

Сложность %d из 3. Веса навыков отряда:
бесстрашие — %d, сила — %d, мобильность — %d, харизма — %d, интеллект — %d.
Каждый ненулевой вес объясни событием в самом сюжете. Главная задача соответствует наибольшему весу. Навыки с нулём не должны требоваться.
Бесстрашие нужно при прямой опасности, сила — чтобы поднять или удержать тяжесть, мобильность — для погони или трудного подъёма, харизма — чтобы поддержать или убедить, интеллект — чтобы сопоставить улики или найти решение.
Не называй навыки, цифры баланса, героев и состав команды. Диспетчер должен догадаться по обстоятельствам.

Ориентир для этой комбинации: «%s». Придумай другую ситуацию с похожими препятствиями и настроением. Не копируй заголовок и текст.
Лёгкий вызов — одна бытовая просьба. Средний — несколько связанных задач. Сложный — серьёзная спасательная операция для команды.
Юмор допустим в правдоподобных неловких ситуациях. При угрозе жизни пиши серьёзно. Без говорящих предметов, магии и абсурда.

Ответ — только JSON без Markdown. Title — заголовок до 70 символов, Text — сам звонок до 200 символов, District — район из списка Центр, Речной, Север, Запад, Парковый, Южный.
{"Title":"...","Text":"...","District":"..."}`, t.Level, t.Need[0], t.Need[1], t.Need[2], t.Need[3], t.Need[4], t.Text)
}

// Модель сочиняет сюжет. Числа и баланс остаются под контролем сервера.
func (g generator) story(t Template) (Story, bool) {
	if g.key == "" {
		return Story{}, false
	}
	prompt := storyPrompt(t)
	body, _ := json.Marshal(map[string]any{"model": g.model, "messages": []map[string]string{{"role": "user", "content": prompt}}, "response_format": map[string]string{"type": "json_object"}, "thinking": map[string]string{"type": "disabled"}, "max_tokens": 350})
	req, _ := http.NewRequest("POST", g.url, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+g.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 7 * time.Second}).Do(req)
	if err != nil {
		return Story{}, false
	}
	defer res.Body.Close()
	var answer struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&answer) != nil || len(answer.Choices) == 0 {
		return Story{}, false
	}
	var s Story
	err = json.Unmarshal([]byte(answer.Choices[0].Message.Content), &s)
	valid := err == nil
	for i, field := range []string{s.Title, s.Text, s.District} {
		valid = valid && strings.TrimSpace(field) != "" && len([]rune(field)) <= []int{70, 200, 32}[i]
	}
	return s, valid
}

func newGenerator() generator {
	endpoint := "https://api.deepseek.com/chat/completions"
	model := os.Getenv("DEEPSEEK_MODEL")
	if os.Getenv("DEEPSEEK_PROVIDER") == "cheapvibecode" {
		endpoint = "https://cheapvibecode.ru/v1/chat/completions"
		if model == "" {
			model = "deepseek-v4.1-flash-1214"
		}
	} else if model == "" {
		model = "deepseek-flash"
	}
	return generator{endpoint, os.Getenv("DEEPSEEK_API_KEY"), model}
}
