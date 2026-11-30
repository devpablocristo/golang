FROM golang:1.22.3-alpine3.20 AS go-base
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

FROM go-base AS dev
ENV CGO_ENABLED=0
RUN go install github.com/air-verse/air@v1.52.3
CMD ["air", "-c", ".air.toml"]

FROM go-base AS build
COPY main.go ./
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /inventory .

FROM scratch
COPY --from=build /inventory /inventory
USER 65532:65532
EXPOSE 8080
CMD ["/inventory"]
