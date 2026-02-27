package handlers

/*
sales.go
--------
Responsabilidad:
- Flujo de ventas (UI HTML):
  1) Formulario de nueva venta (GET/POST)
  2) Listado de ventas del día (GET)
  3) Detalle de una venta por ID (GET)

Decisiones clave:
- Se utiliza transacción SQL (BEGIN/COMMIT/ROLLBACK) para garantizar consistencia:
  - Si falla cualquier paso (descontar stock, insertar items, etc.) se revierte todo.
- Se usa actualización de stock "atómica" con condición (stock >= qty) para evitar stock negativo.
- Se agrupan productos repetidos antes de procesar la venta (product_id -> qty total).
*/

import (
	"net/http"
	"strconv"
	"strings"

	"inventario-ventas/db"
)

// ==========================================================
// MODELOS DE VISTA (VIEW MODELS)
// ==========================================================

// ProductOption representa un producto disponible para ser vendido.
// Se usa en el <select> del formulario de venta.
type ProductOption struct {
	ID    int
	Name  string
	Price float64
	Stock int
}

// SaleNewView es el modelo de vista del formulario de nueva venta.
type SaleNewView struct {
	Products []ProductOption // Productos con stock disponibles para selección
	Error    string          // Mensaje de error para mostrar en la UI
	OK       string          // Mensaje OK (opcional, si se usa)
}

// ==========================================================
// HANDLER: CREAR VENTA (GET/POST)
// ==========================================================
//
// SaleNew:
//   - GET: renderiza el formulario de venta.
//   - POST: procesa el formulario, valida, crea la venta en DB,
//     descuenta stock, crea items y actualiza el total.
func SaleNew(w http.ResponseWriter, r *http.Request) {

	// Cargar productos disponibles para el selector (<select>)
	products, err := loadProductsForSale()
	if err != nil {
		http.Error(w, "No se pudo cargar productos", http.StatusInternalServerError)
		return
	}

	view := SaleNewView{Products: products}

	// Render del formulario (modo lectura)
	if r.Method == http.MethodGet {
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}

	// ===================== POST =====================
	// Parse del formulario (application/x-www-form-urlencoded)
	if err := r.ParseForm(); err != nil {
		view.Error = "Formulario inválido"
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}

	// Datos del cliente (normalizados con TrimSpace)
	customerName := strings.TrimSpace(r.FormValue("customer_name"))
	customerID := strings.TrimSpace(r.FormValue("customer_id"))

	// Validación mínima
	if customerName == "" || customerID == "" {
		view.Error = "Nombre y cédula son obligatorios"
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}

	// Arrays enviados por el formulario:
	// product_id[] y quantity[]
	pids := r.Form["product_id"]
	qtys := r.Form["quantity"]

	// Validación de consistencia (deben existir y tener la misma longitud)
	if len(pids) == 0 || len(qtys) == 0 || len(pids) != len(qtys) {
		view.Error = "Debes agregar al menos 1 producto válido"
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}

	// Agrupar productos repetidos: product_id -> cantidad total
	// Esto evita duplicar líneas y permite consolidar cantidades.
	items := map[int]int{}

	for i := 0; i < len(pids); i++ {
		pid, err1 := strconv.Atoi(pids[i])
		qty, err2 := strconv.Atoi(qtys[i])

		// Validación: enteros válidos y positivos
		if err1 != nil || err2 != nil || pid <= 0 || qty <= 0 {
			view.Error = "Producto/cantidad inválidos"
			Templates.ExecuteTemplate(w, "sale_new.html", view)
			return
		}

		items[pid] += qty
	}

	if len(items) == 0 {
		view.Error = "Debes agregar al menos 1 producto válido"
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}

	// ===================== TRANSACCIÓN =====================
	// Garantiza consistencia:
	// - Se crea la venta
	// - Se descuentan stocks
	// - Se insertan ítems
	// - Se actualiza total
	// Todo o nada.
	tx, err := db.DB.Begin()
	if err != nil {
		view.Error = "No se pudo iniciar transacción"
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}
	// Rollback por defecto (se anula si hacemos Commit exitoso)
	defer tx.Rollback()

	// Crear cabecera de venta (total = 0 por ahora; se calcula luego)
	res, err := tx.Exec(
		"INSERT INTO sales (customer_name, customer_id, total) VALUES (?, ?, 0)",
		customerName, customerID,
	)
	if err != nil {
		view.Error = "No se pudo crear la venta"
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}

	// ID generado por la BD
	saleID64, _ := res.LastInsertId()
	saleID := int(saleID64)

	// Acumulador de total de la venta
	var total float64

	// Procesar cada producto consolidado
	for pid, qty := range items {

		// ===================== LECTURA DE PRECIO =====================
		// Se toma el precio actual en BD (fuente de verdad).
		// Esto evita confiar en valores enviados por el frontend.
		var price float64
		err = tx.QueryRow("SELECT price FROM products WHERE id = ?", pid).Scan(&price)
		if err != nil {
			view.Error = "Producto no existe"
			Templates.ExecuteTemplate(w, "sale_new.html", view)
			return
		}

		// ===================== DESCUENTO DE STOCK ATÓMICO =====================
		// Update condicional:
		// - Solo descuenta si stock >= qty.
		// - Evita stock negativo incluso con concurrencia.
		ur, err := tx.Exec(
			"UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?",
			qty, pid, qty,
		)
		if err != nil {
			view.Error = "Error actualizando stock"
			Templates.ExecuteTemplate(w, "sale_new.html", view)
			return
		}

		// Si no afectó filas => no se cumplió la condición (stock insuficiente)
		affected, _ := ur.RowsAffected()
		if affected == 0 {
			view.Error = "Stock insuficiente para uno de los productos"
			Templates.ExecuteTemplate(w, "sale_new.html", view)
			return
		}

		// ===================== INSERT DE ÍTEM =====================
		subtotal := float64(qty) * price
		total += subtotal

		_, err = tx.Exec(
			"INSERT INTO sale_items (sale_id, product_id, quantity, price, subtotal) VALUES (?, ?, ?, ?, ?)",
			saleID, pid, qty, price, subtotal,
		)
		if err != nil {
			view.Error = "No se pudo guardar detalle de venta"
			Templates.ExecuteTemplate(w, "sale_new.html", view)
			return
		}
	}

	// Actualizar total final de la venta (cabecera)
	_, err = tx.Exec("UPDATE sales SET total = ? WHERE id = ?", total, saleID)
	if err != nil {
		view.Error = "No se pudo actualizar total"
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}

	// Confirmar transacción
	if err := tx.Commit(); err != nil {
		view.Error = "No se pudo confirmar la venta"
		Templates.ExecuteTemplate(w, "sale_new.html", view)
		return
	}

	// Post-Redirect-Get: redirigir luego de POST exitoso
	http.Redirect(w, r, "/reports/daily", http.StatusSeeOther)
}

// ==========================================================
// HELPERS: CARGAR PRODUCTOS DISPONIBLES
// ==========================================================
//
// loadProductsForSale:
// - Devuelve productos con stock > 0 ordenados por nombre.
// - Se usa para poblar el selector del formulario de ventas.
func loadProductsForSale() ([]ProductOption, error) {
	rows, err := db.DB.Query("SELECT id, name, price, stock FROM products WHERE stock > 0 ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ProductOption
	for rows.Next() {
		var p ProductOption
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// ==========================================================
// LISTADO DE VENTAS DEL DÍA
// ==========================================================

// SaleTodayRow representa una fila para la vista "ventas de hoy".
type SaleTodayRow struct {
	ID           int
	TimeStr      string // Hora formateada (HH:MM)
	CustomerName string
	CustomerID   string
	Total        float64
}

// SalesTodayView modelo de vista para la página sales_today.html.
type SalesTodayView struct {
	Rows []SaleTodayRow
}

// SalesToday:
// - Lista las ventas del día actual (zona local).
// - Ordena de más reciente a más antigua.
func SalesToday(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`
		SELECT id,
		       strftime('%H:%M', date, 'localtime') as hhmm,
		       customer_name,
		       customer_id,
		       total
		FROM sales
		WHERE DATE(date) = DATE('now','localtime')
		ORDER BY date DESC;
	`)
	if err != nil {
		http.Error(w, "No se pudo cargar ventas de hoy", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var view SalesTodayView
	for rows.Next() {
		var s SaleTodayRow
		if err := rows.Scan(&s.ID, &s.TimeStr, &s.CustomerName, &s.CustomerID, &s.Total); err != nil {
			http.Error(w, "Error leyendo ventas", http.StatusInternalServerError)
			return
		}
		view.Rows = append(view.Rows, s)
	}

	Templates.ExecuteTemplate(w, "sales_today.html", view)
}

// ==========================================================
// DETALLE DE VENTA POR ID
// ==========================================================

// SaleDetailRow representa un ítem del detalle de venta.
type SaleDetailRow struct {
	ProductName string
	Qty         int
	Price       float64
	Subtotal    float64
}

// SaleDetailView representa la cabecera y el detalle completo de una venta.
type SaleDetailView struct {
	ID           int
	DateStr      string // Fecha (YYYY-MM-DD)
	TimeStr      string // Hora (HH:MM)
	CustomerName string
	CustomerID   string
	Total        float64
	Items        []SaleDetailRow
}

// SaleDetail:
// - Obtiene el saleID desde la URL (ej: /sales/123).
// - Evita colisiones con rutas reservadas (/sales/new, /sales/today).
// - Carga cabecera y items.
// - Renderiza sale_detail.html.
func SaleDetail(w http.ResponseWriter, r *http.Request) {

	// Extraer ID desde path: /sales/{id}
	idStr := strings.TrimPrefix(r.URL.Path, "/sales/")
	idStr = strings.TrimSpace(idStr)

	// Evitar colisiones con rutas especiales
	if idStr == "" || idStr == "new" || idStr == "today" {
		http.NotFound(w, r)
		return
	}

	// Parse y validación de ID
	saleID, err := strconv.Atoi(idStr)
	if err != nil || saleID <= 0 {
		http.NotFound(w, r)
		return
	}

	var v SaleDetailView
	v.ID = saleID

	// Cargar cabecera de venta
	err = db.DB.QueryRow(`
		SELECT customer_name, customer_id,
		       strftime('%Y-%m-%d', date, 'localtime') as d,
		       strftime('%H:%M', date, 'localtime') as t,
		       total
		FROM sales
		WHERE id = ?;
	`, saleID).Scan(&v.CustomerName, &v.CustomerID, &v.DateStr, &v.TimeStr, &v.Total)

	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Cargar items del detalle
	items, err := db.DB.Query(`
		SELECT p.name, si.quantity, si.price, si.subtotal
		FROM sale_items si
		JOIN products p ON p.id = si.product_id
		WHERE si.sale_id = ?
		ORDER BY p.name;
	`, saleID)
	if err != nil {
		http.Error(w, "No se pudo cargar detalle", http.StatusInternalServerError)
		return
	}
	defer items.Close()

	for items.Next() {
		var it SaleDetailRow
		if err := items.Scan(&it.ProductName, &it.Qty, &it.Price, &it.Subtotal); err != nil {
			http.Error(w, "Error leyendo detalle", http.StatusInternalServerError)
			return
		}
		v.Items = append(v.Items, it)
	}

	Templates.ExecuteTemplate(w, "sale_detail.html", v)
}
