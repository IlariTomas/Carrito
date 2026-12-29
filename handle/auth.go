package handle

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	sqlc "carrito.com/db/sqlc"
	"carrito.com/views"
)

// --- LOGIN ---
func LoginHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			ProcessLoginHandler(queries)(w, r)
		} else {
			getLoginHandler()(w, r)
		}
	}
}

func getLoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		views.LoginPage().Render(r.Context(), w)
	}
}

func ProcessLoginHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			views.AlertError("Error leyendo datos del formulario").Render(r.Context(), w)
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		usuario := strings.TrimSpace(r.FormValue("usuario"))

		if email == "" || usuario == "" {
			views.AlertError("Completa usuario y email.").Render(r.Context(), w)
			return
		}

		user, err := queries.GetUserByEmail(r.Context(), email)
		if err != nil || user.Email == "" {
			views.AlertError("Usuario no encontrado. Regístrate primero.").Render(r.Context(), w)
			return
		}

		// Mock actual: valida coincidencia básica con el nombre registrado
		if user.NombreUsuario != usuario {
			views.AlertError("Credenciales incorrectas. Intenta de nuevo.").Render(r.Context(), w)
			return
		}

		CrearSesion(w, user)

		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
	}
}

func LogoutHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie := http.Cookie{
			Name:     "session_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Expires:  time.Now().Add(-1 * time.Hour),
			HttpOnly: true,
		}
		http.SetCookie(w, &cookie)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

// --- REGISTRO ---
func RegisterHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			ProcessRegisterHandler(queries)(w, r)
		} else {
			RegisterPageHandler()(w, r)
		}
	}
}

func RegisterPageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		views.RegisterPage().Render(r.Context(), w)
	}
}

func ProcessRegisterHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			views.AlertError("Error leyendo formulario").Render(r.Context(), w)
			return
		}

		nombre := strings.TrimSpace(r.FormValue("usuario"))
		email := strings.TrimSpace(r.FormValue("email"))

		if nombre == "" || email == "" {
			views.AlertError("Nombre y Email son requeridos").Render(r.Context(), w)
			return
		}

		params := sqlc.CreateUserParams{
			NombreUsuario: nombre,
			Email:         email,
		}

		user, err := queries.CreateUser(r.Context(), params)
		if err != nil {
			views.AlertError("Error al registrar: prueba con otro usuario/email.").Render(r.Context(), w)
			return
		}
		log.Print(user)
		CrearSesion(w, user)

		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
	}
}

func CrearSesion(w http.ResponseWriter, usuario sqlc.Usuario) {
	expiration := time.Now().Add(24 * time.Hour)

	cookie := http.Cookie{
		Name:     "session_token",
		Value:    strconv.Itoa(int(usuario.IDUsuario)),
		Expires:  expiration,
		Path:     "/",
		HttpOnly: true,
	}

	http.SetCookie(w, &cookie)
}

func GetHeaderState(r *http.Request, queries *sqlc.Queries) views.HeaderState {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return views.HeaderState{}
	}

	userID, err := strconv.Atoi(cookie.Value)
	if err != nil || userID <= 0 {
		return views.HeaderState{}
	}

	user, err := queries.GetUser(r.Context(), int32(userID)) // ajustá al nombre de tu query si es distinto
	if err != nil {
		return views.HeaderState{IsLoggedIn: true}
	}

	isAdmin := strings.EqualFold(user.Email, "admin@test.com") // o tu columna de rol si existe en sqlc.Usuario
	return views.HeaderState{
		IsLoggedIn: true,
		IsAdmin:    isAdmin,
	}
}
