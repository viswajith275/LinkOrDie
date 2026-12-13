FROM golang:1.27.3-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api \
    && CGO_ENABLED=0 go build -o /out/worker ./cmd/worker \
    && CGO_ENABLED=0 go build -o /out/email_worker ./cmd/email_worker

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S linkordie \
    && adduser -S -G linkordie linkordie
WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=build /out/worker /app/worker
COPY --from=build /out/email_worker /app/email_worker
COPY --from=build /src/static /app/static
USER linkordie

CMD ["/app/api"]
