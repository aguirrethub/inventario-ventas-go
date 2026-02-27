"""
session.py
-----------
Configuración central de la base de datos para el proyecto Inmobiliaria.

Responsabilidad:
- Crear el engine de SQLAlchemy.
- Configurar el sessionmaker.
- Definir la clase base para los modelos ORM.
- Proveer la dependencia get_db() para FastAPI.

Patrón aplicado:
- Session per request (una sesión por petición HTTP).
"""

from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker, DeclarativeBase


# ==========================================================
# CONFIGURACIÓN DE BASE DE DATOS
# ==========================================================

# URL de conexión SQLite.
# "sqlite:///./inmobiliaria.db"
#  - Tres barras: ruta relativa al proyecto
#  - El archivo se crea automáticamente si no existe.
DATABASE_URL = "sqlite:///./inmobiliaria.db"


# Creación del engine (conector principal hacia la BD).
# check_same_thread=False es necesario en SQLite
# cuando se trabaja con frameworks como FastAPI (uso concurrente).
engine = create_engine(
    DATABASE_URL,
    connect_args={"check_same_thread": False}  # Requerido por SQLite
)


# ==========================================================
# SESSION FACTORY
# ==========================================================

# sessionmaker crea una fábrica de sesiones.
# autocommit=False → los cambios requieren commit explícito.
# autoflush=False  → evita flush automático antes de queries.
SessionLocal = sessionmaker(
    autocommit=False,
    autoflush=False,
    bind=engine
)


# ==========================================================
# BASE DECLARATIVA
# ==========================================================

class Base(DeclarativeBase):
    """
    Clase base para todos los modelos ORM.

    Todos los modelos del sistema deben heredar de Base.
    Esto permite que SQLAlchemy:
    - Registre las tablas.
    - Genere metadatos.
    - Permita futuras migraciones.
    """
    pass


# ==========================================================
# DEPENDENCIA PARA FASTAPI
# ==========================================================

def get_db():
    """
    Dependencia de FastAPI para inyección de sesión de base de datos.

    Flujo:
    1. Se crea una nueva sesión por request.
    2. Se inyecta en el endpoint mediante Depends(get_db).
    3. Al finalizar la petición, la sesión se cierra automáticamente.

    Esto evita:
    - Conexiones abiertas innecesariamente.
    - Fugas de memoria.
    - Problemas de concurrencia.
    """
    db = SessionLocal()
    try:
        yield db
    finally:
        db.close()