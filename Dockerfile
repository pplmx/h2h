FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /usr/local/bin/h2h .

FROM alpine:3.22

COPY --from=builder /usr/local/bin/h2h /usr/local/bin/h2h
ENTRYPOINT ["h2h"]
