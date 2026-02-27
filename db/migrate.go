package db

/*
migrate.go
----------
Responsabilidad:
- Crear el esquema mínimo de la base SQLite (tablas) si aún no existe.
- Permitir que la app arranque “en limpio” sin depender de scripts externos.

Enfoque:
- Migración simple: CREATE TABLE IF NOT EXISTS.
- No maneja versionado de migraciones (para eso se usaría golang-migrate,
  goose o similar). Para un proyecto académico es totalmente válido.
*/

import "log"

/*
Migrate
-------
Ejecuta las sentencias de creación de tablas necesarias para el sistema.

Tablas creadas:
- products: catálogo de productos con stock.
- sales: cabecera de venta (cliente, fecha, total).
- sale_items: detalle de venta (líneas por producto), con llaves foráneas.

Requisito:
- DB debe estar inicializada previamente con Connect().
*/
func Migrate() {

	// ===================== PRODUCTS =====================
	// Tabla principal de productos.
	// - id autoincremental
	// - name, price, stock obligatorios
	productTable := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL,
		stock INTEGER NOT NULL
	);`

	// ===================== SALES =====================
	// Cabecera de ventas.
	// - customer_name y customer_id: identificación del comprador
	// - date: fecha de creación automática
	// - total: total monetario de la venta
	saleTable := `
	CREATE TABLE IF NOT EXISTS sales (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		customer_name TEXT NOT NULL,
		customer_id TEXT NOT NULL,
		date DATETIME DEFAULT CURRENT_TIMESTAMP,
		total REAL NOT NULL
	);`

	// ===================== SALE ITEMS =====================
	// Detalle por ítems de una venta.
	// - sale_id: referencia a sales
	// - product_id: referencia a products
	// - quantity, price, subtotal: datos de la línea
	//
	// Nota SQLite:
	// - Las foreign keys existen, pero para que se apliquen de verdad
	//   se recomienda habilitar PRAGMA foreign_keys = ON.
	saleItemsTable := `
	CREATE TABLE IF NOT EXISTS sale_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sale_id INTEGER,
		product_id INTEGER,
		quantity INTEGER NOT NULL,
		price REAL NOT NULL,
		subtotal REAL NOT NULL,
		FOREIGN KEY (sale_id) REFERENCES sales(id),
		FOREIGN KEY (product_id) REFERENCES products(id)
	);`

	// ===================== EJECUCIÓN =====================
	// Se ejecuta en orden lógico: primero tablas base, luego tablas dependientes.
	// Cualquier fallo es crítico => se detiene la aplicación.
	if _, err := DB.Exec(productTable); err != nil {
		log.Fatal(err)
	}

	if _, err := DB.Exec(saleTable); err != nil {
		log.Fatal(err)
	}

	if _, err := DB.Exec(saleItemsTable); err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Migraciones ejecutadas correctamente")
}
