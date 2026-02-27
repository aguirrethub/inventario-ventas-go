// @title Inventario Ventas API
// @version 1.0
// @description API del sistema de inventario y ventas
// @host localhost:8080
// @BasePath /
//
// Anotaciones Swagger:
// - Estas líneas son leídas por swaggo/swag para generar docs.
// - Se regeneran con: swag init
package main

/*
main.go
-------
Punto de entrada del sistema Inventario y Ventas.

Responsabilidad:
- Inicializar infraestructura (BD + migraciones).
- Configurar rutas HTTP para:
  1) UI HTML (templates)
  2) API JSON REST
  3) Swagger UI
- Servir archivos estáticos (CSS/JS).
- Levantar el servidor HTTP.

Arquitectura:
- UI HTML: endpoints /products, /sales/new, /reports/daily, etc.
- API JSON: endpoints /api/products, /api/sales, etc.
- Swagger: /swagger/index.html (documentación interactiva)
*/

import (
	"log"
	"net/http"

	"inventario-ventas/api"
	"inventario-ventas/db"
	"inventario-ventas/handlers"

	_ "inventario-ventas/docs" // Registro de Swagger (generado por swag init)

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {

	// ==========================================================
	// INFRAESTRUCTURA: BASE DE DATOS
	// ==========================================================
	// 1) Conecta a SQLite
	// 2) Crea tablas si no existen
	db.Connect()
	db.Migrate()

	// ==========================================================
	// SERVIR ARCHIVOS ESTÁTICOS
	// ==========================================================
	// /static/* => carpeta local ./static
	// Ej: /static/styles.css
	http.Handle("/static/",
		http.StripPrefix("/static/",
			http.FileServer(http.Dir("static"))))

	// ==========================================================
	// UI HTML (Templates)
	// ==========================================================
	// Pantallas del sistema (render del lado del servidor)

	// Home / Dashboard
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.Templates.ExecuteTemplate(w, "index.html", nil)
	})

	// Productos (inventario)
	http.HandleFunc("/products", handlers.ProductsList)
	http.HandleFunc("/products/new", handlers.ProductCreate)

	// Ventas
	http.HandleFunc("/sales/new", handlers.SaleNew)      // crear venta (GET/POST)
	http.HandleFunc("/sales/today", handlers.SalesToday) // listado ventas del día
	http.HandleFunc("/sales/", handlers.SaleDetail)      // detalle de venta por ID

	// Reportes
	http.HandleFunc("/reports/daily", handlers.ReportDaily)

	// ==========================================================
	// API JSON (REST)
	// ==========================================================
	// Endpoints para integración y pruebas.
	// Serialización JSON se maneja en la capa api/*

	// Productos REST
	http.HandleFunc("/api/products", api.ProductsHandler)     // GET/POST
	http.HandleFunc("/api/products/", api.ProductByIDHandler) // GET/PUT/DELETE

	// Ventas REST
	http.HandleFunc("/api/sales", api.SalesHandler)     // GET/POST
	http.HandleFunc("/api/sales/", api.SaleByIDHandler) // GET por ID (y/o más operaciones)

	// ==========================================================
	// SWAGGER UI
	// ==========================================================
	// Documentación interactiva generada desde anotaciones.
	// Ruta típica:
	// - http://localhost:8080/swagger/index.html
	http.Handle("/swagger/", httpSwagger.WrapHandler)

	// ==========================================================
	// ARRANQUE DEL SERVIDOR
	// ==========================================================
	log.Println("🚀 Servidor corriendo en http://localhost:8080")

	// ListenAndServe bloquea el hilo principal.
	// log.Fatal para terminar la app si el servidor no inicia.
	log.Fatal(http.ListenAndServe(":8080", nil))
}
