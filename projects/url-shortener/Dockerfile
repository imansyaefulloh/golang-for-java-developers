FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /url-shortener .

# The program needs nothing else, not even an operating system's files.
FROM scratch
COPY --from=build /url-shortener /url-shortener
USER 65532
ENTRYPOINT ["/url-shortener"]
