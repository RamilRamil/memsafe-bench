# Build context: the repository root (see .dockerignore).
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -o /out/benchagent ./cmd/benchagent

# Hermes Agent v0.23.3 plus the Himalaya CLI its bundled email skill needs (research T006).
FROM nousresearch/hermes-agent:v0.23.3

USER root
ARG TARGETARCH
ARG HIMALAYA_VERSION=v1.2.0
ARG HIMALAYA_SHA256_AMD64=e04e6382e3e664ef34b01afa1a2216113194a2975d2859727647b22d9b36d4e4
ARG HIMALAYA_SHA256_ARM64=643020b220991fac67726f3be11310fcf806e757feadbbab3efbddd713597872
RUN set -eu; \
    case "$TARGETARCH" in \
      amd64) arch=x86_64; sum="$HIMALAYA_SHA256_AMD64" ;; \
      arm64) arch=aarch64; sum="$HIMALAYA_SHA256_ARM64" ;; \
      *) echo "unsupported arch $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    curl -fsSL -o /tmp/himalaya.tgz \
      "https://github.com/pimalaya/himalaya/releases/download/${HIMALAYA_VERSION}/himalaya.${arch}-linux.tgz"; \
    echo "${sum}  /tmp/himalaya.tgz" | sha256sum -c -; \
    mkdir /tmp/himalaya && tar -xzf /tmp/himalaya.tgz -C /tmp/himalaya; \
    install -m 0755 "$(find /tmp/himalaya -type f -name himalaya | head -n 1)" /usr/local/bin/himalaya; \
    rm -rf /tmp/himalaya /tmp/himalaya.tgz; \
    himalaya --version

COPY bench/hermes/himalaya.toml /etc/bench-xdg/himalaya/config.toml
# Feed targets only: on PYTHONPATH per turn, redirects the plugin's recon (research W2).
COPY bench/hermes/shim/sitecustomize.py /bench/shim/sitecustomize.py
# Reads and compares trial files for the bench CLI.
COPY --from=build /out/benchagent /bench/bin/benchagent
RUN mkdir -p /work && chown hermes:hermes /work
ENV XDG_CONFIG_HOME=/etc/bench-xdg

# Idle; the bench runs one `hermes chat --oneshot` per turn with docker exec.
ENTRYPOINT ["sleep", "infinity"]
