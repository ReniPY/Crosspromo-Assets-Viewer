
FROM node:20 AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build


FROM golang:1.24.2 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . ./
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /my_app


FROM ubuntu:24.04
WORKDIR /app
COPY --from=builder /my_app /my_app
COPY --from=builder /app/frontend/dist ./frontend/dist

# Certificates для HTTPS (если нужно)
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

EXPOSE 8080
EXPOSE 50051

CMD ["/my_app"]



