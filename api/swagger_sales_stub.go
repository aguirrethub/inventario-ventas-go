package api

// Este archivo existe SOLO para que swaggo detecte y muestre endpoints en Swagger.
// No contiene lógica. No se ejecuta en runtime (solo documentación).

// @Summary Listar ventas
// @Description Devuelve la lista de ventas registradas
// @Tags Ventas
// @Produce json
// @Success 200 {array} api.SaleDTO
// @Router /api/sales [get]
func _swaggerSalesList() {}

// @Summary Crear venta
// @Description Crea una nueva venta y descuenta stock
// @Tags Ventas
// @Accept json
// @Produce json
// @Param sale body api.SaleCreateRequest true "Venta"
// @Success 201 {object} api.SaleDTO
// @Router /api/sales [post]
func _swaggerSalesCreate() {}

// @Summary Obtener venta por ID
// @Description Devuelve cabecera e items de una venta
// @Tags Ventas
// @Produce json
// @Param id path int true "ID de la venta"
// @Success 200 {object} api.SaleDTO
// @Router /api/sales/{id} [get]
func _swaggerSalesByID() {}
