# Builds the control-room image from the repo root:
#   docker build -f deploy/Dockerfile .

# ---- 1. Frontend ---------------------------------------------------------
FROM node:22-alpine AS web
WORKDIR /web
# Install dependencies first so Docker caches them between code changes.
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

# ---- 2. Go binary --------------------------------------------------------
FROM golang:1.27 AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
# The built frontend gets embedded into the control-room binary.
COPY --from=web /web/dist web/dist
# Static binary (no C libraries), so it runs on the minimal image below.
RUN CGO_ENABLED=0 go build -trimpath -o /out/control-room ./cmd/control-room

# ---- 3. Runtime image (no shell, no package manager) ---------------------
FROM gcr.io/distroless/static-debian12 AS control-room
COPY --from=go /out/control-room /control-room
EXPOSE 8080
ENTRYPOINT ["/control-room"]
