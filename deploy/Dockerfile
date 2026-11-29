# Builds both images from the repo root:
#   docker build -f deploy/Dockerfile --target control-room .
#   docker build -f deploy/Dockerfile --target workload .

# ---- 1. Frontend ---------------------------------------------------------
FROM node:22-alpine AS web
WORKDIR /web
# Install dependencies first so Docker caches them between code changes.
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

# ---- 2. Go binaries ------------------------------------------------------
FROM golang:1.27 AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY demo/ demo/
COPY web/embed.go web/
# The built frontend gets embedded into the control-room binary.
COPY --from=web /web/dist web/dist
# Static binaries (no C libraries), so they run on the minimal images below.
RUN CGO_ENABLED=0 go build -trimpath -o /out/control-room ./cmd/control-room \
 && CGO_ENABLED=0 go build -trimpath -o /out/workload ./demo/cmd/workload

# ---- 3. Runtime images (no shell, no package manager) --------------------
FROM gcr.io/distroless/static-debian12 AS control-room
COPY --from=go /out/control-room /control-room
EXPOSE 8080
ENTRYPOINT ["/control-room"]

FROM gcr.io/distroless/static-debian12 AS workload
COPY --from=go /out/workload /workload
ENTRYPOINT ["/workload"]
