# --- build stage ---
FROM golang:1.25-alpine AS build
WORKDIR /src

# Dependencies first for layer caching (this project has none, but keep the shape).
COPY go.mod ./
RUN go mod download

COPY . .
# Static, stripped binary so it runs on a minimal base image.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/beeriokart .

# An empty, correctly-owned data dir so the runtime user can write state.
RUN mkdir -p /out/data

# --- runtime stage ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/beeriokart /app/beeriokart
COPY --from=build --chown=65532:65532 /out/data /data

# State (tournament.json, players.json) is written to the working directory.
WORKDIR /data
USER 65532:65532

ENV ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/app/beeriokart"]
