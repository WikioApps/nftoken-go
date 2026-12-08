FROM golang:1.25-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off
COPY go.mod ./
COPY *.go ./
COPY web/ ./web/
RUN --mount=type=cache,target=/root/.cache/go-build go build -trimpath -ldflags="-s -w" -o /out/bot .

FROM alpine:3.23
WORKDIR /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
RUN mkdir data && chown 65532:65532 data
COPY --from=build /out/bot ./bot
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/bot"]
