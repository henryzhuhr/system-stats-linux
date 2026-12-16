FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
COPY VERSION ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.buildVersion=$(cat VERSION)" -o /stats ./cmd/stats

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /stats /stats
COPY LICENSE VERSION /
ENV GIN_MODE=release
USER 65534:65534
ENTRYPOINT ["/stats"]
