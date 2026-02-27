# Sistema de Inventario y Ventas (Go + SQLite + HTML)

Aplicación web para gestión de **productos**, **ventas multi-producto** y **control automático de inventario**.  
Permite registrar ventas sin manejar base de datos de clientes (solo se captura **nombre** y **cédula** en la venta), descuenta stock de forma segura y genera reportes diarios para cierre de caja.

---

## 1. Objetivo del proyecto

Desarrollar un sistema web simple y funcional para una tienda, que permita:

- Registrar productos con stock inicial.
- Registrar ventas con múltiples productos.
- Descontar inventario automáticamente al confirmar una venta.
- Evitar ventas cuando el stock es insuficiente (validación estricta).
- Visualizar inventario actualizado.
- Generar reporte de cierre del día (ventas, total, ticket promedio, productos vendidos).
- Consultar ventas del día y ver el detalle por venta.

---

## 2. Características principales

- **Gestión de Productos**
  - Crear productos (nombre, precio, stock).
  - Listar productos e inventario disponible.

- **Ventas**
  - Venta con múltiples productos.
  - Captura de cliente: **nombre** y **cédula** (sin tabla de clientes).
  - Validación de stock (no permite vender más de lo disponible).
  - Descuento de stock **atómico** (dentro de transacción).

- **Reportes**
  - **Cierre del día** con:
    - Número de ventas
    - Total vendido
    - Ticket promedio
    - Productos vendidos (cantidad y subtotal)
  - **Ventas de hoy** (listado) y **detalle** por venta

---

## 3. Tecnologías utilizadas

- **Lenguaje:** Go (Golang)
- **Base de datos:** SQLite
- **Frontend:** HTML + CSS + JavaScript (templates server-side)
- **Servidor:** `net/http`
- **Driver SQLite:** `modernc.org/sqlite` (sin CGO, compatible en Windows)

---

## 4. Arquitectura del proyecto

Estructura por responsabilidades (separación lógica):

## 5. Modelo de datos (SQLite)

La base se guarda en el archivo: `store.db`

### Tablas

**products**
- `id` (PK)
- `name`
- `price`
- `stock`

**sales**
- `id` (PK)
- `customer_name`
- `customer_id`
- `date` (timestamp automático)
- `total`

**sale_items**
- `id` (PK)
- `sale_id` (FK -> sales.id)
- `product_id` (FK -> products.id)
- `quantity`
- `price` (precio unitario en el momento de la venta)
- `subtotal`

> Nota técnica: el precio se guarda en `sale_items` para mantener historial; si el precio del producto cambia en el futuro, las ventas antiguas se conservan correctas.

---

## 6. Rutas disponibles (Endpoints)

| Ruta | Método | Descripción |
|------|--------|-------------|
| `/` | GET | Página principal |
| `/products` | GET | Lista inventario |
| `/products/new` | POST | Crear producto |
| `/sales/new` | GET/POST | Crear venta multi-producto |
| `/reports/daily` | GET | Reporte de cierre del día |
| `/sales/today` | GET | Listado de ventas del día |
| `/sales/{id}` | GET | Detalle de una venta |

---

## 7. Instalación y ejecución

### Requisitos
- Go 1.22+ (recomendado)
- Windows / Linux / macOS

### Ejecutar el proyecto
Desde la raíz del proyecto:

```bash
go mod tidy
go run main.go
http://localhost:8080