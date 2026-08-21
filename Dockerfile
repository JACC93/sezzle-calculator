# --- Etapa 1: Construcción del Frontend ---
FROM node:20-alpine AS frontend-builder
WORKDIR /app/frontend

COPY frontend/package*.json ./
RUN npm install

COPY frontend/ ./
RUN npm run build

# --- Etapa 2: Construcción del Backend  ---
FROM golang:1.22-alpine AS backend-builder
WORKDIR /app/backend

COPY backend/go.mod ./
COPY backend/*.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# --- Etapa 3: Imagen Final de Producción ---
FROM alpine:latest
WORKDIR /app

COPY --from=backend-builder /app/backend/server .
COPY --from=frontend-builder /app/frontend/dist ./static

EXPOSE 8092
CMD ["./server"]