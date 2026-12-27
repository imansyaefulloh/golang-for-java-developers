# The api: one program, without a shell or any other tool.
FROM golang:1.27.5-trixie AS build
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /src
COPY server .
RUN go build -trimpath -ldflags='-s -w' -o /out/api ./cmd/api

FROM scratch
COPY --from=build /out/api /api
USER 65532:65532
ENTRYPOINT ["/api"]
