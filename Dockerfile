FROM golang:1.24.5 AS builder

WORKDIR /app 

COPY . .

RUN go build -o app

LABEL maintainer="Jbader & ahalmerbati"
LABEL description="ASCII Art Web, Dockerized"
LABEL version="1.0"

CMD ["./app"] 