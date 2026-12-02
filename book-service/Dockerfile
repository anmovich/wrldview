FROM golang:bookworm
COPY ../. /app
WORKDIR /app
RUN apt-get update && apt-get install -y make
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
RUN go mod tidy
RUN go build /app/cmd/main.go

CMD ["go", "run", "/app/cmd/main.go"]
