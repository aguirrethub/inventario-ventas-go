package handlers

/*
products.go
-----------
Responsabilidad:
- Manejar las solicitudes HTTP relacionadas con productos.
- Interactuar con la base de datos.
- Renderizar vistas HTML.

Este handler pertenece a la capa de presentación (HTTP).
Actualmente accede directamente a la base de datos (acoplamiento simple).
En una arquitectura más avanzada, esto pasaría por una capa service.
*/

import (
	"net/http"
	"strconv"

	"inventario-ventas/db"
	"inventario-ventas/models"
)

// ==========================================================
// LISTAR PRODUCTOS
// ==========================================================
//
// ProductsList:
// - Consulta todos los productos.
// - Los ordena por ID descendente.
// - Envía el resultado al template products.html.
func ProductsList(w http.ResponseWriter, r *http.Request) {

	// Consulta SQL directa.
	rows, err := db.DB.Query("SELECT id, name, price, stock FROM products ORDER BY id DESC")
	if err != nil {
		http.Error(w, "Error consultando productos", http.StatusInternalServerError)
		return
	}
	defer rows.Close() // Liberación segura de recursos

	// Slice dinámico para almacenar resultados
	var products []models.Product

	// Iteración de filas resultantes
	for rows.Next() {
		var p models.Product

		// Escaneo de columnas hacia struct
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			http.Error(w, "Error leyendo productos", http.StatusInternalServerError)
			return
		}

		products = append(products, p)
	}

	// Renderizado de vista HTML con datos
	Templates.ExecuteTemplate(w, "products.html", products)
}

// ==========================================================
// CREAR PRODUCTO
// ==========================================================
//
// ProductCreate:
// - Valida que el método sea POST.
// - Lee datos del formulario.
// - Valida entradas.
// - Inserta en base de datos.
// - Redirige al listado.
func ProductCreate(w http.ResponseWriter, r *http.Request) {

	// Seguridad básica: solo permitir POST
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/products", http.StatusSeeOther)
		return
	}

	// Lectura de datos del formulario
	name := r.FormValue("name")

	// Conversión de tipos
	price, _ := strconv.ParseFloat(r.FormValue("price"), 64)
	stock, _ := strconv.Atoi(r.FormValue("stock"))

	// Validaciones mínimas
	if name == "" || price < 0 || stock < 0 {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Inserción en base de datos (consulta parametrizada)
	_, err := db.DB.Exec(
		"INSERT INTO products (name, price, stock) VALUES (?, ?, ?)",
		name, price, stock,
	)
	if err != nil {
		http.Error(w, "No se pudo guardar el producto", http.StatusInternalServerError)
		return
	}

	// Redirección tras operación exitosa (Post-Redirect-Get pattern)
	http.Redirect(w, r, "/products", http.StatusSeeOther)
}
