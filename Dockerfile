# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY internal/ internal/
COPY tests/ tests/

FROM builder AS test
RUN go test -v ./...

FROM builder AS build
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/universal-sonar ./cmd/universal-sonar

FROM sonarsource/sonar-scanner-cli:11.2
LABEL org.opencontainers.image.source="https://github.com/nemethzozzi/universal-sonar"
LABEL org.opencontainers.image.description="Zero-Configuration SonarQube Scanner for Web Projects"

ENV GIT_CONFIG_COUNT=1 \
    GIT_CONFIG_KEY_0=safe.directory \
    GIT_CONFIG_VALUE_0=*

USER root
RUN npm install -g prettier@3 && npm cache clean --force

COPY --from=build /out/universal-sonar /usr/local/bin/universal-sonar

USER scanner-cli
ENTRYPOINT ["/usr/local/bin/universal-sonar"]
CMD ["analyze"]

