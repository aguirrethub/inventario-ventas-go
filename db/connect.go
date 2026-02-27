package db

/*
Package db
-----------
Este paquete encapsula toda la configuración y conexión a la base de datos.

Responsabilidad:
- Inicializar la conexión SQLite.
- Exponer una instancia global reutilizable (*sql.DB).
- Validar que la conexión esté operativa antes de usarla.

Nota:
Se utiliza el driver "modernc.org/sqlite", que es 100% Go (no requiere CGO).
*/

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite" // Driver SQLite (registro implícito en database/sql)
)

/*
DB
---
Instancia global de la conexión a base de datos.

Se mantiene como variable global para permitir su reutilización
en todo el proyecto sin necesidad de pasarla explícitamente
por cada capa (simplificación para proyecto académico).

En un entorno más complejo podría inyectarse mediante DI.
*/
var DB *sql.DB

/*
Connect
--------
Inicializa la conexión a la base de datos SQLite.

Proceso:
1. Abre la conexión con sql.Open().
2. Verifica conectividad real con Ping().
3. Asigna la instancia a la variable global DB.
4. Detiene la aplicación si ocurre un error crítico.

Este método debe ejecutarse al iniciar la aplicación (main.go).
*/
func Connect() {

	// Apertura de conexión a SQLite.
	// "store.db" es el archivo físico de la base de datos.
	database, err := sql.Open("sqlite", "store.db")
	if err != nil {
		log.Fatal("Error conectando a la base:", err)
	}

	// Verificación real de conexión.
	// sql.Open no garantiza conexión inmediata, Ping sí.
	if err = database.Ping(); err != nil {
		log.Fatal("No se pudo conectar a SQLite:", err)
	}

	// Asignación a variable global
	DB = database

	log.Println("✅ Base de datos conectada correctamente")
}
