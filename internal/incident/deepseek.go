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
	return fmt.Sprintf(`Напиши по-русски один звонок в городскую службу супергероев. Это живая речь от первого лица. В 2–4 коротких фразах покажи конкретную проблему, почему звонящий сам не справляется и о чём просит.

Сложность %d из 3. Веса навыков отряда:
бесстрашие — %d, сила — %d, мобильность — %d, харизма — %d, интеллект — %d.
Самый высокий вес задаёт главную задачу. Каждый ненулевой вес должен быть нужен по сюжету. Бесстрашие — опасность, сила — тяжесть, мобильность — погоня или подъём, харизма — убедить или успокоить, интеллект — разобраться по уликам или найти решение. Покажи препятствия через факты, не перечисляй нужные качества, баллы и героев.
Пример механики: «%s». Придумай новую ситуацию с другими людьми, местом и причиной. Не пересказывай пример.
Уровень 1 — бытовая просьба, 2 — две связанные трудности, 3 — спасательная операция.
Если все в безопасности, сделай ситуацию смешной за счёт одной неловкой, узнаваемой детали. Выбери один приём: ирония профессии, неудачная попытка произвести впечатление, семейное недоразумение или неожиданная причина спешки. Звонящий говорит совершенно серьёзно. Без отдельной шутки в конце.
При угрозе здоровью или жизни пиши серьёзно. Без магии, говорящих вещей, мемов и канцелярита. Проверь про себя: кто где находится, почему возникла проблема и как именно просьба её решит.

Только JSON. Title — 2–5 слов без разгадки. Text — до 150 символов с пробелами, без приветствия. District — Центр, Речной, Север, Запад, Парковый или Южный.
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
