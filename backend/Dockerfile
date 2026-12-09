# sqlc binary (the repo does not commit generated code, so the image generates it)
FROM sqlc/sqlc:1.28.0 AS sqlc

FROM golang:1.24-alpine AS build
WORKDIR /src
COPY --from=sqlc /workspace/sqlc /usr/local/bin/sqlc
COPY . .
# Generates internal/concepts/* and go.sum inside the image, so no local Go or sqlc is needed.
RUN sqlc generate && go mod tidy \
 && CGO_ENABLED=0 go build -o /out/api ./cmd/api && CGO_ENABLED=0 go build -o /out/seed ./cmd/seed

# Used by `docker compose --profile tools run --rm test-api`
FROM build AS test
CMD ["go", "test", "./..."]

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /out/seed /
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/api"]
