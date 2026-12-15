FROM golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59 AS build
WORKDIR /src
COPY services/orchestrator/go.mod services/orchestrator/go.sum ./
RUN go mod download
COPY services/orchestrator/cmd ./cmd
COPY services/orchestrator/internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/orchestrator ./cmd/orchestrator

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN apk add --no-cache python3 py3-pip tesseract-ocr tesseract-ocr-data-eng \
    && python3 -m venv /opt/worker-python \
    && /opt/worker-python/bin/pip install --no-cache-dir --only-binary=:all: pypdfium2==5.15.2
ARG KNOWLEDGEOS_ENABLE_S3=0
RUN if [ "$KNOWLEDGEOS_ENABLE_S3" = "1" ]; then \
      /opt/worker-python/bin/pip install --no-cache-dir 'boto3==1.40.0'; \
    fi
COPY --from=build /out/orchestrator /usr/local/bin/orchestrator
COPY services/worker/knowledgeos_worker /opt/worker/knowledgeos_worker
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/orchestrator"]
