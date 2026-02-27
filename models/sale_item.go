package models

/*
sale_item.go
------------
Representa el detalle de una venta dentro del sistema.

Conceptualmente:
- Una venta (sales) puede tener múltiples ítems (sale_items).
- Cada ítem corresponde a un producto específico vendido en una cantidad determinada.

Este struct modela la tabla "sale_items" en la base de datos,
con un campo adicional para uso exclusivo de presentación.
*/

type SaleItem struct {

	// ===================== COLUMNAS BD =====================

	ID        int     // Identificador único del ítem (PK)
	SaleID    int     // FK hacia la tabla sales (cabecera de venta)
	ProductID int     // FK hacia la tabla products
	Quantity  int     // Cantidad vendida del producto
	Price     float64 // Precio unitario al momento de la venta
	Subtotal  float64 // Quantity * Price (persistido para integridad histórica)

	// ===================== CAMPO NO PERSISTENTE =====================

	// ProductName:
	// Campo auxiliar utilizado solo para mostrar en vistas (HTML).
	// No corresponde a una columna en la tabla sale_items.
	// Se completa mediante JOIN con la tabla products.
	ProductName string
}
