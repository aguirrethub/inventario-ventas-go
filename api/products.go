package api

/*
products.go
-----------
API REST (JSON) para gestión de productos.

Responsabilidad:
- Exponer endpoints HTTP bajo /api/products con serialización JSON.
- Implementar operaciones CRUD:
  - GET    /api/products         → listar
  - POST   /api/products         → crear
  - GET    /api/products/{id}    → obtener por ID
  - PUT    /api/products/{id}    → actualizar
  - DELETE /api/products/{id}    → eliminar

Notas:
- La base de datos (SQLite) es la fuente de verdad.
- La capa API usa helpers:
  - readJSON(): decodifica body JSON.
  - writeJSON(): responde JSON con status code.
  - errorJSON(): responde errores en JSON con status code.
*/

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"inventario-ventas/db"
)

// ==========================================================
// ENDPOINT: /api/products
// ==========================================================
//
// Este handler soporta:
// - GET  → lista productos
// - POST → crea producto
//
// Swagger se genera a partir de anotaciones (swaggo/swag).

// ===== Swagger: GET /api/products =====

// @Summary Listar productos
// @Description Devuelve la lista de productos
// @Tags Productos
// @Produce json
// @Success 200 {array} api.Product
// @Router /api/products [get]

// ===== Swagger: POST /api/products =====

// @Summary Crear producto
// @Description Crea un producto nuevo
// @Tags Productos
// @Accept json
// @Produce json
// @Param product body api.Product true "Producto"
// @Success 201 {object} api.Product
// @Router /api/products [post]
func ProductsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	// ===================== GET: LISTAR =====================
	case http.MethodGet:
		// Consulta de productos, ordenados del más reciente al más antiguo.
		rows, err := db.DB.Query(`SELECT id, name, price, stock FROM products ORDER BY id DESC`)
		if err != nil {
			errorJSON(w, 500, "Error consultando productos")
			return
		}
		defer rows.Close()

		// Slice de salida (respuesta JSON)
		out := []Product{}

		for rows.Next() {
			var p Product

			// Mapeo de columnas BD → struct API
			// Nota: en BD es "name", pero en API exponemos "nombre".
			if err := rows.Scan(&p.ID, &p.Nombre, &p.Precio, &p.Stock); err != nil {
				errorJSON(w, 500, "Error leyendo productos")
				return
			}
			out = append(out, p)
		}

		// Respuesta exitosa
		writeJSON(w, 200, out)

	// ===================== POST: CREAR =====================
	case http.MethodPost:
		// DTO de entrada (evita acoplar el struct Product si quisieras cambios futuros)
		var in struct {
			Nombre string  `json:"nombre"`
			Precio float64 `json:"precio"`
			Stock  int     `json:"stock"`
		}

		// Decodificar JSON de entrada
		if err := readJSON(r, &in); err != nil {
			errorJSON(w, 400, "JSON inválido")
			return
		}

		// Validaciones mínimas de negocio
		if strings.TrimSpace(in.Nombre) == "" || in.Precio <= 0 || in.Stock < 0 {
			errorJSON(w, 400, "Datos inválidos (nombre, precio > 0, stock >= 0)")
			return
		}

		// Inserción segura con placeholders (evita SQL Injection)
		res, err := db.DB.Exec(
			`INSERT INTO products(name, price, stock) VALUES(?, ?, ?)`,
			in.Nombre, in.Precio, in.Stock,
		)
		if err != nil {
			errorJSON(w, 500, "Error creando producto")
			return
		}

		// Obtener ID creado por autoincrement
		newID, _ := res.LastInsertId()

		// Responder el recurso creado (patrón REST)
		p := Product{ID: int(newID), Nombre: in.Nombre, Precio: in.Precio, Stock: in.Stock}
		writeJSON(w, 201, p)

	// ===================== MÉTODO NO SOPORTADO =====================
	default:
		// 405 Method Not Allowed: endpoint existe, método no permitido.
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// ==========================================================
// ENDPOINT: /api/products/{id}
// ==========================================================
//
// Handler CRUD por ID:
// - GET    → obtener
// - PUT    → actualizar
// - DELETE → eliminar
//
// Nota de parseo:
// - Se extrae el ID desde el path, eliminando el prefijo "/api/products/".

// @Summary Obtener, actualizar o eliminar producto por ID
// @Tags Productos
// @Produce json
// @Param id path int true "ID del producto"
// @Success 200 {object} api.Product
// @Router /api/products/{id} [get]
// @Router /api/products/{id} [put]
// @Router /api/products/{id} [delete]
func ProductByIDHandler(w http.ResponseWriter, r *http.Request) {

	// Extraer ID del path
	idStr := strings.TrimPrefix(r.URL.Path, "/api/products/")
	id, err := strconv.Atoi(idStr)

	// Validación básica del identificador
	if err != nil || id <= 0 {
		errorJSON(w, 400, "ID inválido")
		return
	}

	switch r.Method {

	// ===================== GET: OBTENER POR ID =====================
	case http.MethodGet:
		var p Product

		// QueryRow para un solo registro
		err := db.DB.QueryRow(
			`SELECT id, name, price, stock FROM products WHERE id = ?`,
			id,
		).Scan(&p.ID, &p.Nombre, &p.Precio, &p.Stock)

		// Manejo explícito del caso "no existe"
		if err == sql.ErrNoRows {
			errorJSON(w, 404, "Producto no encontrado")
			return
		}
		if err != nil {
			errorJSON(w, 500, "Error consultando producto")
			return
		}

		writeJSON(w, 200, p)

	// ===================== PUT: ACTUALIZAR =====================
	case http.MethodPut:
		var in struct {
			Nombre string  `json:"nombre"`
			Precio float64 `json:"precio"`
			Stock  int     `json:"stock"`
		}

		// Decodificar JSON
		if err := readJSON(r, &in); err != nil {
			errorJSON(w, 400, "JSON inválido")
			return
		}

		// Validaciones de entrada
		if strings.TrimSpace(in.Nombre) == "" || in.Precio <= 0 || in.Stock < 0 {
			errorJSON(w, 400, "Datos inválidos (nombre, precio > 0, stock >= 0)")
			return
		}

		// UPDATE parametrizado
		res, err := db.DB.Exec(
			`UPDATE products SET name = ?, price = ?, stock = ? WHERE id = ?`,
			in.Nombre, in.Precio, in.Stock, id,
		)
		if err != nil {
			errorJSON(w, 500, "Error actualizando producto")
			return
		}

		// RowsAffected permite detectar "no existe" sin hacer SELECT previo
		aff, _ := res.RowsAffected()
		if aff == 0 {
			errorJSON(w, 404, "Producto no encontrado")
			return
		}

		// Responder recurso actualizado
		writeJSON(w, 200, Product{ID: id, Nombre: in.Nombre, Precio: in.Precio, Stock: in.Stock})

	// ===================== DELETE: ELIMINAR =====================
	case http.MethodDelete:
		res, err := db.DB.Exec(`DELETE FROM products WHERE id = ?`, id)
		if err != nil {
			errorJSON(w, 500, "Error eliminando producto")
			return
		}

		// Si no afectó filas => no existía
		aff, _ := res.RowsAffected()
		if aff == 0 {
			errorJSON(w, 404, "Producto no encontrado")
			return
		}

		// Respuesta simple: confirmación de eliminación
		writeJSON(w, 200, map[string]any{"deleted": id})

	// ===================== MÉTODO NO SOPORTADO =====================
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
