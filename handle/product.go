package handle

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	sqlc "carrito.com/db/sqlc"
	"carrito.com/views"
)

func headerStateFromUser(user sqlc.Usuario) views.HeaderState {
	return views.HeaderState{
		IsLoggedIn: true,
		IsAdmin:    strings.EqualFold(user.Email, "admin@test.com"), // ajustá a tu columna de rol si existe
	}
}

// Handler principal con proteccion de login
func IndexPageHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		idInt, err := strconv.Atoi(cookie.Value)
		if err != nil || idInt <= 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, err := queries.GetUser(r.Context(), int32(idInt))
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		header := headerStateFromUser(user)
		if err := views.Layout(header).Render(r.Context(), w); err != nil {
			log.Printf("Error al renderizar Layout: %v", err)
			http.Error(w, "Error al renderizar la vista", http.StatusInternalServerError)
		}
	}
}

func ProductsHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			listProdHandler(queries)(w, r) // GET /products
		case http.MethodPost:
			createProdHandler(queries)(w, r) // POST /products
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

// Producto: POST /products
func createProdHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Error leyendo formulario", http.StatusBadRequest)
			return
		}

		nombre := r.FormValue("nombre_producto")
		descripcion := r.FormValue("descripcion")
		precio := r.FormValue("precio")
		stockStr := r.FormValue("stock")
		categoria := r.FormValue("categoria")
		imagen := r.FormValue("imagen")

		if nombre == "" || precio == "" {
			http.Error(w, "Nombre y Precio son requeridos", http.StatusBadRequest)
			return
		}

		stock, err := strconv.Atoi(stockStr)
		if err != nil {
			http.Error(w, "Stock inválido", http.StatusBadRequest)
			return
		}

		req := sqlc.CreateProdParams{
			NombreProducto: nombre,
			Descripcion:    descripcion,
			Precio:         precio,
			Stock:          int32(stock),
			Categoria:      categoria,
			Imagen:         imagen,
		}

		if _, err = queries.CreateProd(r.Context(), req); err != nil {
			http.Error(w, "Error al crear producto: "+err.Error(), http.StatusInternalServerError)
			return
		}

		productos, err := queries.ListProd(r.Context())
		if err != nil {
			http.Error(w, "Error cargando productos: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		if err := views.ProductListDelete(productos).Render(r.Context(), w); err != nil {
			log.Printf("Error al renderizar ProductListDelete: %v", err)
		}
	}
}

// Producto: GET /products
func listProdHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := views.ProductView().Render(r.Context(), w); err != nil {
			log.Printf("Error al renderizar ProductView: %v", err)
			http.Error(w, "Error al renderizar la vista", http.StatusInternalServerError)
		}
	}
}

// PRODUCTOS INDIVIDUALES
func ProductHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodDelete:
			deleteProdHandler(queries)(w, r) // DELETE /products/{id}
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

// Producto: DELETE /products/{id}
func deleteProdHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/products/")
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			http.Error(w, "ID de producto inválido", http.StatusBadRequest)
			return
		}

		if err = queries.DeleteProd(r.Context(), int32(id)); err != nil {
			http.Error(w, "Error al eliminar producto: "+err.Error(), http.StatusInternalServerError)
			return
		}

		productos, err := queries.ListProd(r.Context())
		if err != nil {
			http.Error(w, "Error cargando productos: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		if err := views.ProductListDelete(productos).Render(r.Context(), w); err != nil {
			log.Printf("Error al renderizar ProductListDelete: %v", err)
		}
	}
}

// Handler para /list-products (HTMX/templ)
func ListProductsHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		productos, err := fetchSortedProducts(r, queries)
		if err != nil {
			log.Printf("Error al obtener productos para templ: %v", err)
			http.Error(w, "Error al obtener productos: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if err := views.ProductList(productos).Render(r.Context(), w); err != nil {
			log.Printf("Error al renderizar ProductList: %v", err)
		}
	}
}

func ListProductsViewHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		productos, err := fetchSortedProducts(r, queries)
		if err != nil {
			log.Printf("Error al obtener productos para templ: %v", err)
			http.Error(w, "Error al obtener productos: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if err := views.ProductListDelete(productos).Render(r.Context(), w); err != nil {
			log.Printf("Error al renderizar ProductListDelete: %v", err)
		}
	}
}

func fetchSortedProducts(r *http.Request, queries *sqlc.Queries) ([]sqlc.Producto, error) {
	switch r.URL.Query().Get("sort") {
	case "price-asc":
		return queries.ListProductsByPriceAsc(r.Context())
	case "price-desc":
		return queries.ListProductsByPriceDesc(r.Context())
	default:
		return queries.ListProd(r.Context())
	}
}

func LayoutHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := GetHeaderState(r, queries)
		if err := views.Layout(header).Render(r.Context(), w); err != nil {
			log.Printf("Error al renderizar Layout: %v", err)
			http.Error(w, "Error al renderizar la vista", http.StatusInternalServerError)
		}
	}
}
