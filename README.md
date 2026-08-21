# Sezzle Calculator App

Aplicación web de calculadora full-stack desarrollada con Go (Backend) y React + TypeScript (Frontend), empaquetada con Docker.

## Tecnologías Utilizadas

* **Backend:** Go (Golang) con `net/http` nativo.
* **Frontend:** React, TypeScript, Vite.
* **Testing:** Vitest, React Testing Library, Go `testing` package.
* **Contenedorización:** Docker, Docker Compose.

---

## Requisitos Previos

* [Docker](https://www.docker.com/) y Docker Compose instalados.
* Node.js v20+ y Go 1.22+ (solo para desarrollo local sin Docker).

---

## Ejecución con Docker (Recomendado)

Para levantar la aplicación completa (Frontend + Backend) en un solo contenedor de producción:

1. **Construir y levantar la imagen:**
   ```bash
   docker compose up --
   
  * Nota: si en tu terminal te pide permisos de administrador, debes ejecutarlo como: 
    ```bash
    sudo docker compose up --build 
   
---
## Ejecución de Pruebas Unitarias y Cobertura
* Backend (Go)
  Para ejecutar las pruebas del servidor y ver la cobertura de código:
  ```bash
  cd backend
  go test -v -coverprofile=coverage.out ./...
  go tool cover -func=coverage.out

* Frontend (React + Vitest)
  Para ejecutar la suite de pruebas del cliente y generar el reporte de cobertura:
  ```bash
  cd frontend
  npm install
  npm run coverage
  
---
## Funcionalidades Principales
* Evaluación de expresiones matematicas compuestas (1 + 2 + 3 = 6).

* Soporte para operaciones básicas (+, -, *, /), módulo (%), potencia (^) y raíz cuadrada (√).

* Manejo y prevención de errores (división por cero, raíz de números negativos).

* Interfaz responsiva y amigable.

---

## Paso final
* Una vez que termine de correr, solo ingresas a http://localhost:8092 en tu navegador para ver la calculadora funcionando.

