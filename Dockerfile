# syntax=docker/dockerfile:1
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
ARG VERSION=1.0.2
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X quanticobit.com/qbshield/internal/core.Version=${VERSION}" -o /out/qbshield ./cmd/qbshield \
 && mkdir -p /out/data && chown 65532:65532 /out/data

FROM scratch
LABEL org.opencontainers.image.title="QuanticoShield" \
      org.opencontainers.image.description="Antivírus e auditor de segurança (CLI, TUI, painel web e API remota)" \
      org.opencontainers.image.vendor="QuanticoBit" \
      org.opencontainers.image.url="https://www.quanticobit.com"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /etc/passwd /etc/passwd
COPY --from=build /out/qbshield /qbshield
COPY --from=build --chown=65532:65532 /out/data /data
ENV QBSHIELD_HOME=/data SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
USER 65532:65532
VOLUME ["/data"]
# painel/API remotos em HTTPS (TLS 1.3) + token; o painel local em 127.0.0.1 não é alcançável de fora do contêiner
EXPOSE 8766
ENTRYPOINT ["/qbshield"]
CMD ["daemon", "--remote", "0.0.0.0:8766"]
