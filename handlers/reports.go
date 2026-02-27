package handlers

/*
report_daily.go
---------------
Responsabilidad:
- Generar el reporte diario de ventas (por producto) para la fecha actual.
- Calcular KPIs básicos: total vendido, número de ventas, ticket promedio.
- Renderizar la vista HTML del reporte.

Notas de diseño:
- Se usa agregación SQL (SUM/COUNT) para eficiencia.
- La fecha del reporte se filtra con DATE('now','localtime') para usar zona local.
*/

import (
	"net/http"

	"inventario-ventas/db"
)

// ==========================================================
// MODELOS DE VISTA (VIEW MODELS)
// ==========================================================
//
// Estos structs no representan entidades del dominio,
// sino datos ya transformados para ser consumidos por la vista HTML.

type DailyRow struct {
	ProductName string  // Nombre del producto
	Qty         int     // Cantidad total vendida del producto en el día
	Subtotal    float64 // Total vendido por producto (sumatoria de subtotales)
}

type DailyReportView struct {
	Rows       []DailyRow // Ranking de productos vendidos (detalle)
	Total      float64    // Total vendido del día (sumatoria de subtotales)
	SalesCount int        // Número de ventas del día (cabeceras en sales)
	AvgTicket  float64    // Ticket promedio = Total / SalesCount
}

// ==========================================================
// HANDLER: REPORTE DIARIO
// ==========================================================
//
// ReportDaily:
// - Construye un reporte de ventas del día actual.
// - Agrupa por producto y ordena por subtotal descendente.
// - Calcula métricas generales (total, cantidad de ventas, ticket promedio).
// - Renderiza report_daily.html.
func ReportDaily(w http.ResponseWriter, r *http.Request) {

	// Consulta agregada:
	// - SUM(si.quantity) → total de unidades vendidas por producto
	// - SUM(si.subtotal) → total vendido por producto
	// - COALESCE(...,0)  → evita NULL cuando no hay registros
	//
	// Filtro:
	// - DATE(s.date) = DATE('now','localtime') → solo ventas del día actual (zona local)
	rows, err := db.DB.Query(`
		SELECT 
			p.name, 
			COALESCE(SUM(si.quantity),0) as qty, 
			COALESCE(SUM(si.subtotal),0) as subtotal
		FROM sale_items si
		JOIN sales s ON s.id = si.sale_id
		JOIN products p ON p.id = si.product_id
		WHERE DATE(s.date) = DATE('now','localtime')
		GROUP BY p.id, p.name
		ORDER BY subtotal DESC;
	`)
	if err != nil {
		http.Error(w, "No se pudo generar reporte", http.StatusInternalServerError)
		return
	}
	defer rows.Close() // Cierre de cursor/resultset

	// Contenedor para datos del reporte (view model)
	var data DailyReportView

	// Construcción del detalle del reporte y total general
	for rows.Next() {
		var row DailyRow

		// Escaneo de columnas hacia el struct de vista
		if err := rows.Scan(&row.ProductName, &row.Qty, &row.Subtotal); err != nil {
			http.Error(w, "Error leyendo reporte", http.StatusInternalServerError)
			return
		}

		// Acumulación en memoria (para render en HTML)
		data.Rows = append(data.Rows, row)

		// KPI: Total vendido del día
		data.Total += row.Subtotal
	}

	// KPI: Número de ventas del día (cuenta cabeceras en "sales")
	// Nota: se ignora el error intencionalmente para no romper el reporte
	// si falla el conteo; en producción convendría manejarlo explícitamente.
	_ = db.DB.QueryRow(`
		SELECT COUNT(*) 
		FROM sales 
		WHERE DATE(date) = DATE('now','localtime')
	`).Scan(&data.SalesCount)

	// KPI: Ticket promedio (evita división por cero)
	if data.SalesCount > 0 {
		data.AvgTicket = data.Total / float64(data.SalesCount)
	}

	// Render final del reporte en vista HTML
	Templates.ExecuteTemplate(w, "report_daily.html", data)
}
