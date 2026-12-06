FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /alates ./cmd/alates

FROM alpine:3.20
WORKDIR /data
COPY --from=builder /alates /usr/local/bin/alates
EXPOSE 8080
ENV ALATES_ADDR=":8080"
ENV ALATES_DB="/data/alates.db"
ENV ALATES_UPLOADS="/data/uploads"
CMD ["alates"]
