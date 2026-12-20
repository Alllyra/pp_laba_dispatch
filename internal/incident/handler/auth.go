package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"sdn/internal/incident/service"
)

// авторизация
func auth(signIn func(string, string) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Login, Password string }
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Некорректный формат данных для входа", http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(input.Login)
		if name == "" || len(name) > 60 || len(input.Password) < 6 || len(input.Password) > 72 {
			http.Error(w, "Укажите логин и пароль от 6 до 72 байт", 400)
			return
		}

		token, err := signIn(name, input.Password)
		switch err {
		case nil:
			http.SetCookie(w, &http.Cookie{Name: "sdn", Value: token, HttpOnly: true, SameSite: http.SameSiteStrictMode, Path: "/"})
			respond(w, name, nil)
		case service.ErrTaken:
			http.Error(w, err.Error(), 409)
		case service.ErrCredentials:
			http.Error(w, err.Error(), 401)
		default:
			http.Error(w, "Не удалось сохранить профиль", 500)
		}
	}
}
