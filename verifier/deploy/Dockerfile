# NOT_RUN: this image was not built or started where the rest was tested, which
# has no Docker. The systemd unit was. Build from the root of the repository:
#   docker build -f verifier/deploy/Dockerfile -t argus-verify .
FROM golang:1.26.12-bookworm AS build
COPY . /src
RUN cd /src/verifier && CGO_ENABLED=0 go build -trimpath -o /argus-verify ./cmd/argus-verify

FROM ubuntu:24.04
# gcc links Rust programs, python3 runs the sandbox controls, and tini collects the
# processes that every sandbox leaves behind. The gateway refuses to start without.
RUN apt-get update && apt-get install -y --no-install-recommends bubblewrap ca-certificates gcc git libc6-dev python3 tini util-linux && rm -rf /var/lib/apt/lists/* \
 && useradd --system --home-dir /var/lib/argus-verify --create-home argus
COPY --from=build /argus-verify /usr/local/bin/argus-verify
USER argus
ENTRYPOINT ["/usr/bin/tini", "--", "/usr/local/bin/argus-verify"]
CMD ["serve", "--config", "/etc/argus-verify/gateway.json"]
