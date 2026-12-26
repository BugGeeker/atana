# syntax=docker/dockerfile:1
# 构建上下文为仓库根目录：docker build -f backend/Dockerfile -t atana .

FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/atana .

FROM alpine:3.22
RUN apk add --no-cache ffmpeg ca-certificates tzdata
ENV TZ=Asia/Shanghai \
    ATANA_ADDR=:8888 \
    ATANA_DATA_DIR=/app/data \
    ATANA_STATIC_DIR=/app/dist \
    ATANA_SCRAPERS_DIR=/app/scrapers
WORKDIR /app
COPY --from=backend /out/atana /app/atana
COPY --from=frontend /src/frontend/dist /app/dist
RUN mkdir -p /app/data/media /app/scrapers
EXPOSE 8888
VOLUME ["/app/data", "/app/scrapers"]
ENTRYPOINT ["/app/atana"]
