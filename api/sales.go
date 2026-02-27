package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"inventario-ventas/db"
)

/*
sales.go
--------
API REST (JSON) para ventas, usando SQLite como única fuente de verdad.

Endpoints:
- GET  /api/sales        → lista ventas (cabecera)
- POST /api/sales        → crea venta (transacción; descuenta stock; inserta items)
- GET  /api/sales/{id}   → detalle de venta (cabecera + items)

Decisión clave:
- Persistencia real en BD (sin estado en memoria).
- UPDATE atómico de stock: stock = stock - qty WHERE stock >= qty
- Total calculado con precio actual de BD (fuente de verdad).
*/

// ==========================================================
// DTOs (entrada/salida JSON) — usados por Swagger
// ==========================================================

// SaleItemDTO representa un ítem recibido/enviado por la API.
type SaleItemDTO struct {
	ProductID   int     `json:"product_id"`             // ID del producto
	Cantidad    int     `json:"cantidad"`               // Cantidad vendida
	Precio      float64 `json:"precio,omitempty"`       // Precio unitario (respuesta)
	Subtotal    float64 `json:"subtotal,omitempty"`     // Cantidad * Precio (respuesta)
	ProductName string  `json:"product_name,omitempty"` // Nombre del producto (respuesta)
}

// SaleDTO representa una venta (cabecera + items opcionales).
type SaleDTO struct {
	ID           int           `json:"id"`              // ID de la venta
	CustomerName string        `json:"customer_name"`   // Nombre del cliente
	CustomerID   string        `json:"customer_id"`     // Cédula/RUC/ID
	Date         string        `json:"date"`            // DATETIME (string)
	Total        float64       `json:"total"`           // Total venta
	Items        []SaleItemDTO `json:"items,omitempty"` // Detalle (solo en GET /{id})
}

// SaleCreateRequest es el body esperado para crear una venta.
// Separamos este tipo para que Swagger muestre correctamente el contrato.
type SaleCreateRequest struct {
	CustomerName string        `json:"customer_name"`
	CustomerID   string        `json:"customer_id"`
	Items        []SaleItemDTO `json:"items"`
}

// ==========================================================
// /api/sales
// ==========================================================

// SalesHandler maneja /api/sales
//
// @Summary Listar ventas
// @Description Devuelve la lista de ventas registradas
// @Tags Ventas
// @Produce json
// @Success 200 {array} api.SaleDTO
// @Router /api/sales [get]
//
// @Summary Crear venta
// @Description Crea una nueva venta y descuenta stock
// @Tags Ventas
// @Accept json
// @Produce json
// @Param sale body api.SaleCreateRequest true "Venta"
// @Success 201 {object} api.SaleDTO
// @Router /api/sales [post]
func SalesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	// ===================== GET: LISTAR VENTAS =====================
	case http.MethodGet:
		rows, err := db.DB.Query(`
			SELECT id, customer_name, customer_id, date, total
			FROM sales
			ORDER BY date DESC, id DESC;
		`)
		if err != nil {
			errorJSON(w, 500, "Error consultando ventas")
			return
		}
		defer rows.Close()

		out := make([]SaleDTO, 0, 16)
		for rows.Next() {
			var s SaleDTO
			var dt string
			if err := rows.Scan(&s.ID, &s.CustomerName, &s.CustomerID, &dt, &s.Total); err != nil {
				errorJSON(w, 500, "Error leyendo ventas")
				return
			}
			s.Date = dt
			out = append(out, s)
		}
		if err := rows.Err(); err != nil {
			errorJSON(w, 500, "Error iterando ventas")
			return
		}

		writeJSON(w, 200, out)

	// ===================== POST: CREAR VENTA =====================
	case http.MethodPost:
		var in SaleCreateRequest
		if err := readJSON(r, &in); err != nil {
			errorJSON(w, 400, "JSON inválido")
			return
		}

		in.CustomerName = strings.TrimSpace(in.CustomerName)
		in.CustomerID = strings.TrimSpace(in.CustomerID)

		if in.CustomerName == "" || in.CustomerID == "" {
			errorJSON(w, 400, "customer_name y customer_id son obligatorios")
			return
		}
		if len(in.Items) == 0 {
			errorJSON(w, 400, "La venta debe tener items")
			return
		}

		// Agrupar repetidos: product_id -> cantidad total
		group := map[int]int{}
		for _, it := range in.Items {
			if it.ProductID <= 0 || it.Cantidad <= 0 {
				errorJSON(w, 400, "Item inválido (product_id y cantidad > 0)")
				return
			}
			group[it.ProductID] += it.Cantidad
		}
		if len(group) == 0 {
			errorJSON(w, 400, "La venta debe tener items válidos")
			return
		}

		// Transacción para consistencia
		tx, err := db.DB.Begin()
		if err != nil {
			errorJSON(w, 500, "No se pudo iniciar transacción")
			return
		}
		defer tx.Rollback()

		// Crear cabecera (total = 0 provisional)
		res, err := tx.Exec(
			`INSERT INTO sales(customer_name, customer_id, total) VALUES(?, ?, 0)`,
			in.CustomerName, in.CustomerID,
		)
		if err != nil {
			errorJSON(w, 500, "No se pudo crear la venta")
			return
		}

		saleID64, err := res.LastInsertId()
		if err != nil {
			errorJSON(w, 500, "No se pudo obtener ID de venta")
			return
		}
		saleID := int(saleID64)

		var total float64

		// Insertar items + descontar stock
		for pid, qty := range group {

			// Precio actual desde BD
			var price float64
			err = tx.QueryRow(`SELECT price FROM products WHERE id = ?`, pid).Scan(&price)
			if err == sql.ErrNoRows {
				errorJSON(w, 404, "Producto no existe: "+strconv.Itoa(pid))
				return
			}
			if err != nil {
				errorJSON(w, 500, "Error consultando producto: "+strconv.Itoa(pid))
				return
			}

			// Descontar stock (atómico)
			ur, err := tx.Exec(
				`UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?`,
				qty, pid, qty,
			)
			if err != nil {
				errorJSON(w, 500, "Error actualizando stock")
				return
			}
			aff, _ := ur.RowsAffected()
			if aff == 0 {
				errorJSON(w, 400, "Stock insuficiente para producto: "+strconv.Itoa(pid))
				return
			}

			subtotal := float64(qty) * price
			total += subtotal

			_, err = tx.Exec(
				`INSERT INTO sale_items(sale_id, product_id, quantity, price, subtotal)
				 VALUES(?, ?, ?, ?, ?)`,
				saleID, pid, qty, price, subtotal,
			)
			if err != nil {
				errorJSON(w, 500, "No se pudo guardar detalle de venta")
				return
			}
		}

		// Actualizar total final
		_, err = tx.Exec(`UPDATE sales SET total = ? WHERE id = ?`, total, saleID)
		if err != nil {
			errorJSON(w, 500, "No se pudo actualizar total de venta")
			return
		}

		// Commit
		if err := tx.Commit(); err != nil {
			errorJSON(w, 500, "No se pudo confirmar la venta")
			return
		}

		// Respuesta (la columna date se setea en BD; aquí damos un fallback RFC3339)
		out := SaleDTO{
			ID:           saleID,
			CustomerName: in.CustomerName,
			CustomerID:   in.CustomerID,
			Date:         time.Now().Format(time.RFC3339),
			Total:        total,
		}
		writeJSON(w, 201, out)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// ==========================================================
// /api/sales/{id}
// ==========================================================

// @Summary Obtener venta por ID
// @Description Devuelve cabecera e items de una venta
// @Tags Ventas
// @Produce json
// @Param id path int true "ID de la venta"
// @Success 200 {object} api.SaleDTO
// @Router /api/sales/{id} [get]
func SaleByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/sales/")
	idStr = strings.TrimSpace(idStr)

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		errorJSON(w, 400, "ID inválido")
		return
	}

	switch r.Method {

	case http.MethodGet:
		var s SaleDTO
		var dt string

		err := db.DB.QueryRow(`
			SELECT id, customer_name, customer_id, date, total
			FROM sales
			WHERE id = ?;
		`, id).Scan(&s.ID, &s.CustomerName, &s.CustomerID, &dt, &s.Total)

		if err == sql.ErrNoRows {
			errorJSON(w, 404, "Venta no encontrada")
			return
		}
		if err != nil {
			errorJSON(w, 500, "Error consultando venta")
			return
		}

		s.Date = dt

		rows, err := db.DB.Query(`
			SELECT p.name, si.product_id, si.quantity, si.price, si.subtotal
			FROM sale_items si
			JOIN products p ON p.id = si.product_id
			WHERE si.sale_id = ?
			ORDER BY p.name;
		`, id)
		if err != nil {
			errorJSON(w, 500, "Error consultando items de venta")
			return
		}
		defer rows.Close()

		for rows.Next() {
			var it SaleItemDTO
			if err := rows.Scan(&it.ProductName, &it.ProductID, &it.Cantidad, &it.Precio, &it.Subtotal); err != nil {
				errorJSON(w, 500, "Error leyendo items de venta")
				return
			}
			s.Items = append(s.Items, it)
		}
		if err := rows.Err(); err != nil {
			errorJSON(w, 500, "Error iterando items de venta")
			return
		}

		writeJSON(w, 200, s)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
