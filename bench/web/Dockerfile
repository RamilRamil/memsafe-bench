# Build context: the repository root (see .dockerignore).
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -o /out/benchweb ./cmd/benchweb

FROM scratch
COPY --from=build /out/benchweb /benchweb
ENTRYPOINT ["/benchweb"]
