FROM alpine:3.25 AS styles
ARG TARGETARCH
RUN apk add --no-cache libgcc libstdc++
WORKDIR /src
COPY tailwind.sha256 .
RUN case "$TARGETARCH" in amd64) arch=x64 ;; *) arch=$TARGETARCH ;; esac \
  && file=tailwindcss-linux-$arch-musl \
  && wget -q "https://github.com/tailwindlabs/tailwindcss/releases/download/v4.3.5/$file" \
  && grep " $file\$" tailwind.sha256 | sha256sum -c \
  && chmod +x "$file" && mv "$file" /usr/local/bin/tailwindcss
COPY styles styles
COPY templates templates
RUN tailwindcss --minify -i styles/app.css -o app.css

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=styles /src/app.css static/files/app.css
RUN CGO_ENABLED=0 go build -trimpath -o /pigura . && mkdir /photos

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /pigura /pigura
COPY --from=build --chown=65532:65532 /photos /photos
USER 65532
ENV ADDRESS=:4000 PHOTOS_DIR=/photos
VOLUME /photos
ENTRYPOINT ["/pigura"]
