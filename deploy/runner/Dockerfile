# The container that visitors' code runs in. It has both languages and a filled
# Go build cache, because nothing can be downloaded during a run.
FROM golang:1.27.5-trixie AS go
# Every package of the standard library. With an empty cache, a small program
# would take longer to compile than the time limit allows.
RUN CGO_ENABLED=0 GOTOOLCHAIN=local GOCACHE=/opt/cache go build std \
    && chmod -R a+rX,a-w /opt/cache

FROM debian:trixie-slim
COPY --from=go /usr/local/go /usr/local/go
COPY --from=go /opt/cache /opt/cache
COPY --from=eclipse-temurin:21.0.13.1_2-jdk-noble /opt/java/openjdk /opt/java/openjdk
# LANG makes Java print UTF-8.
ENV PATH=/usr/local/go/bin:/opt/java/openjdk/bin:/usr/bin:/bin \
    JAVA_HOME=/opt/java/openjdk LANG=C.UTF-8 \
    CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off
USER 65532:65532
WORKDIR /tmp
