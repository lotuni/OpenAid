FROM golang:1.27.5-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal ./internal
COPY cmd/resident-import ./cmd/resident-import
COPY cmd/settlement ./cmd/settlement
RUN CGO_ENABLED=0 go build -trimpath -o /out/grant-api . && \
    CGO_ENABLED=0 go build -trimpath -o /out/resident-import ./cmd/resident-import && \
    CGO_ENABLED=0 go build -trimpath -o /out/settlement ./cmd/settlement

FROM debian:bookworm-slim
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/ /usr/local/bin/
RUN mkdir /data && chown 65532:65532 /data
COPY demo-residents.json /opt/grant-api/demo-residents.json
USER 65532:65532
WORKDIR /data
EXPOSE 8080
CMD ["grant-api"]
