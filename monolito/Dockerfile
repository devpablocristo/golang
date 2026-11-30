FROM golang:1.22.3-alpine3.20
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

ENV CGO_ENABLED=0
RUN go install github.com/air-verse/air@v1.52.3

EXPOSE 8080
CMD ["air", "-c", ".air.toml"]
