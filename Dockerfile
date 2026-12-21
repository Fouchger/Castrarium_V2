# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/castrarium ./cmd/castrarium

FROM alpine:3.22
# apk upgrade pulls in fixes for CVEs published after the base image was built.
RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 castrarium \
    && adduser -S -u 10001 -G castrarium castrarium
COPY --from=build /out/castrarium /usr/local/bin/castrarium
USER castrarium
# Fixed internal API port, same as every compose stack (HTTP_ADDR=:6970).
EXPOSE 6970
ENTRYPOINT ["castrarium"]
