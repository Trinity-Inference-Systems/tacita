# Linux release build environment for `scripts/build-linux --docker` (and the
# same steps as CI). build-linux checks the glibc floor of what it ships.
FROM golang:1.24-bookworm
COPY build-deps /usr/local/bin/dictatr-build-deps
RUN dictatr-build-deps x86_64 aarch64
