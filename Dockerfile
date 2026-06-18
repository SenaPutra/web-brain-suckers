FROM node:22-alpine AS webbuild
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS gobuild
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
COPY --from=webbuild /app/web/dist ./internal/server/static
RUN CGO_ENABLED=0 go build -o /brain-sucker ./cmd/server

FROM alpine:3.20
RUN adduser -D -H appuser
COPY --from=gobuild /brain-sucker /brain-sucker
USER appuser
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/health/live || exit 1
ENTRYPOINT ["/brain-sucker"]
