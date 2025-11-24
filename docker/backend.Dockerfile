#1.Builder stage
FROM golang:1.25 AS builder

WORKDIR /app

#  install dependencies
COPY go.mod go.sum ./
RUN go mod download

#Copy the source
COPY . .

#Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

#2. Runtime Stage
FROM gcr.io/distroless/base-debian12 AS runtime 

WORKDIR  /app

#Copy binary from builder
COPY --from=builder  /app/server   /app/server

#Copy migrations
COPY internal/db/migrations ./internal/db/

EXPOSE 8080

ENTRYPOINT [ "/app/server" ]