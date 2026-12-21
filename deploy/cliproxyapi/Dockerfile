# Builds CLIProxyAPI from the pinned upstream commit without cgo (ADR-0014).
# The pin lives only in the ARG below; `make cpa` reads it from here, and
# UPSTREAM.md describes the update. The upstream module has no replace
# directives; sum.golang.org verifies the downloaded source checksum.
# Base images carry tag and multi-arch index digest (#59); update: docs/DEPLOY.md.
FROM golang:1.26-bookworm@sha256:632dff7351799a5a9954a48dc06670ade72ee44e8c351cdc0e5a57af2fea21af AS builder
ARG CPA_VERSION=6db7d4b839d86c5b24e17bbe73bcd4db18ef1b1a
# MIT source stays in the build only; ADR-0016 adds the reviewed refresh barrier.
# ADR-0023: the catalog generator adds models the pinned catalog lacks.
COPY bridge /bridge
COPY catalog/main.go /catalog/main.go
RUN dir=$(go mod download -json github.com/router-for-me/CLIProxyAPI/v8@${CPA_VERSION} \
        | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p') \
    && test -n "$dir" \
    && cp -a "$dir" /src-cpa && chmod -R u+w /src-cpa \
    && /bridge/apply.sh /src-cpa \
    && mkdir -p /out \
    && (cd /catalog && go run main.go /src-cpa/internal/registry/models/models.json /out/models.json) \
    && cd /src-cpa \
    && go test -race -run '^TestTollgatePause' ./sdk/cliproxy/auth \
    && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/cli-proxy-api ./cmd/server \
    && cp LICENSE /out/LICENSE

FROM debian:bookworm-slim@sha256:7ff6ba31527b9e336162fa061746c366c4b2032f4d2cff2078bea43f78efe3f8
# iptables: the entrypoint limits egress to Anthropic (ADR-0017); setpriv
# comes with util-linux from the base image.
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates iptables \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /out/cli-proxy-api /usr/local/bin/cli-proxy-api
COPY --from=builder /out/LICENSE /usr/share/doc/cli-proxy-api/LICENSE
COPY --from=builder /out/models.json /usr/share/cli-proxy-api/models.json
COPY render-config.sh /usr/local/bin/render-config.sh
COPY config.yaml /etc/cliproxyapi/config.template.yaml
COPY entrypoint.sh /usr/local/bin/cpa-entrypoint
# CLIProxyAPI runs as cpa; the named volume inherits the ownership of
# /data/auth. No USER: the entrypoint starts as root only to set the egress
# rules and then drops to cpa without capabilities.
RUN useradd --system --uid 10001 --home-dir /nonexistent --shell /usr/sbin/nologin cpa \
    && mkdir -p /data/auth /run/cpa \
    && chown cpa:cpa /data/auth /run/cpa
# debian-slim has no curl; bash /dev/tcp asks the public /healthz endpoint.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["bash", "-c", "exec 3<>/dev/tcp/127.0.0.1/8317 && printf 'GET /healthz HTTP/1.0\\r\\n\\r\\n' >&3 && grep -q '\"ok\"' <&3"]
ENTRYPOINT ["/usr/local/bin/cpa-entrypoint"]
