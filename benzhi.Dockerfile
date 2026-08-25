FROM golang:1.23
ENV GOPROXY=off GOSUMDB=off CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor ./...
CMD ["sh", "-c", "echo desalplant ready"]
