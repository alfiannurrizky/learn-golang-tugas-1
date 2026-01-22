FROM golang:1.22.2-alpine AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 go build -o myapp .

FROM scratch

COPY --from=builder /app/myapp .

EXPOSE 8080

CMD ["./myapp"]