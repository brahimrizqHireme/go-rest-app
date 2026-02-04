FROM golang:1.25.6-alpine

ENV GOTOOLCHAIN=auto

WORKDIR /app

RUN apk add --no-cache git curl gcc musl-dev

RUN go install github.com/air-verse/air@latest \
    && go install golang.org/x/tools/gopls@latest

COPY go.mod go.sum* ./

RUN go mod download


COPY . .

RUN go mod tidy

EXPOSE 8080

CMD ["air", "-c", "air.toml"]
