package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"
)

type Story struct{ Title, Text, District string }

type Template struct {
	Story
	Need  [5]int32
	Level int
}

var calls = []Template{
	{Story{"Лифт требует отпуск", "Лифт застрял между этажами и просит путёвку в санаторий. Начните с переговоров.", "Центр"}, [5]int32{0, 0, 0, 3, 2}, 1},
	{Story{"Сбежавший холодец", "Холодец обрёл разум и катится к метро. Поймайте его до часа пик.", "Речной"}, [5]int32{2, 2, 3, 0, 0}, 1},
	{Story{"Чайник на орбите", "Чайник забыл выключиться и взлетел. Соседи ждут его к завтраку.", "Север"}, [5]int32{0, 0, 2, 0, 3}, 1},
	{Story{"Кот в мэрии", "Кот занял кресло мэра и подписывает указы лапой. Уговорите его уйти на обед.", "Центр"}, [5]int32{0, 0, 0, 4, 1}, 1},
	{Story{"Забег диванов", "Диван догоняет хозяина, забывшего пульт. Остановите мебель у светофора.", "Парковый"}, [5]int32{2, 4, 0, 0, 0}, 1},
	{Story{"Бунт пылесосов", "Пылесосы оцепили торговый центр и требуют доплату за ковры.", "Центр"}, [5]int32{0, 0, 2, 5, 5}, 2},
	{Story{"Хор будильников", "Весь квартал поёт в шесть утра. Найдите солиста и переведите на выходные.", "Запад"}, [5]int32{0, 1, 2, 4, 4}, 2},
	{Story{"Голубиный налог", "Голуби требуют по батону за проход через площадь. Верните бесплатный проход.", "Речной"}, [5]int32{5, 3, 4, 0, 0}, 2},
	{Story{"Мосту щекотно", "Мост смеётся от проезжающих машин. Придержите конструкцию и успокойте её.", "Речной"}, [5]int32{0, 5, 0, 4, 1}, 2},
	{Story{"Снежный ком долгов", "Счета за отопление слиплись в гигантский шар. Разберите его до оттепели.", "Север"}, [5]int32{5, 5, 1, 0, 0}, 2},
	{Story{"Понедельник повторяется", "Время зациклилось на утренней планёрке. Отмените встречу во всех измерениях.", "Центр"}, [5]int32{0, 2, 4, 7, 7}, 3},
	{Story{"Шаурма спешит домой", "Три тонны шаурмы катятся вниз по проспекту. Нужна команда с большим аппетитом.", "Запад"}, [5]int32{8, 7, 4, 0, 0}, 3},
	{Story{"Второе солнце", "Рекламный щит светит ярче солнца. Поднимитесь на крышу и найдите регулятор.", "Южный"}, [5]int32{4, 2, 8, 0, 5}, 3},
	{Story{"Саммит домовых", "Домовые объявили забастовку. Переговоры идут в трёх подвалах одновременно.", "Парковый"}, [5]int32{0, 3, 4, 8, 4}, 3},
	{Story{"Город уезжает", "Город сложил чемоданы и движется к вокзалу. Убедите его остаться.", "Южный"}, [5]int32{4, 6, 1, 6, 2}, 3},
}

type generator struct{ url, key, model string }

// Модель сочиняет сюжет. Числа и баланс остаются под контролем сервера.
func (g generator) story(t Template) (Story, bool) {
	if g.key == "" {
		return Story{}, false
	}
	prompt := fmt.Sprintf("Придумай новое смешное городское происшествие для супергероев на русском. Сложность %d из 3. Бой, сила, скорость, харизма, интеллект: %v. Ответ только JSON по примеру {\"Title\":\"Бунт ламп\",\"Text\":\"Фонари требуют ночную смену. Уговорите их.\",\"District\":\"Центр\"}. До 200 символов описания.", t.Level, t.Need)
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
		valid = valid && strings.TrimSpace(field) != "" && len([]rune(field)) <= []int{70, 300, 32}[i]
	}
	return s, valid
}

func (s *Shift) choose() (Template, bool) {
	for _, i := range rand.Perm(len(calls)) {
		t := calls[i]
		if !s.has(t.Title) {
			return t, true
		}
	}
	return Template{}, false
}

func (s *Shift) has(title string) bool {
	return slices.ContainsFunc(s.Calls, func(c *Call) bool { return strings.EqualFold(c.Title, title) })
}
