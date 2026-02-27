package models

import "time"

/*
sale.go
-------
Representa la cabecera de una venta dentro del sistema.

Conceptualmente:
- Una venta (sales) agrupa múltiples ítems (sale_items).
- Contiene información del cliente, fecha y total consolidado.

Este struct modela la tabla "sales" en la base de datos.
*/
type Sale struct {

	// ===================== COLUMNAS BD =====================

	ID int
	// Identificador único de la venta (Primary Key).

	CustomerName string
	// Nombre del cliente que realiza la compra.
	// Se guarda directamente para mantener historial incluso si
	// el cliente cambia sus datos en el futuro.

	CustomerID string
	// Identificación del cliente (cédula, RUC, etc.).
	// Se almacena como string para evitar problemas con ceros iniciales.

	Date time.Time
	// Fecha y hora de la venta.
	// Se llena automáticamente en la BD con CURRENT_TIMESTAMP.

	Total float64
	// Total monetario de la venta.
	// Se persiste para:
	// - Mantener integridad histórica.
	// - Evitar recalcular sumando sale_items cada vez.
}
