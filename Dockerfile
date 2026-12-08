FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/platform ./cmd/platform

FROM scratch
COPY --from=build /out/platform /platform
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/platform"]
