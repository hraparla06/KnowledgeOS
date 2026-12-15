FROM golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/gateway ./cmd/gateway

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f AS runtime
COPY --from=build /out/gateway /usr/local/bin/gateway
ENTRYPOINT ["/usr/local/bin/gateway"]

FROM runtime AS s3
RUN apk add --no-cache python3 py3-pip \
    && python3 -m venv /opt/artifact-python \
    && /opt/artifact-python/bin/pip install --no-cache-dir 'boto3==1.40.0'
COPY --from=worker /knowledgeos_worker /opt/artifact-worker/knowledgeos_worker
USER 65532:65532

FROM runtime AS filesystem
USER 65532:65532
