FROM docker.m.daocloud.io/library/golang:1.26.3-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOTOOLCHAIN=local go build -o /out/cableguard .
FROM docker.m.daocloud.io/library/alpine:3.20
COPY --from=build /out/cableguard /usr/local/bin/cableguard
WORKDIR /data
ENTRYPOINT ["cableguard"]
CMD ["--smoke-test", "--db=/data/cableguard.db"]
