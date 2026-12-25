FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/hwpxbridge ./cmd/hwpxbridge

FROM ubuntu:24.04
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl tar gzip libfontconfig1 libfreetype6 libpng16-16 libbrotli1 \
	&& rm -rf /var/lib/apt/lists/* \
	&& useradd --system --uid 65532 --create-home hwpxbridge
ARG RHWP_URL
ARG RHWP_SHA256
RUN test -n "$RHWP_URL" && test -n "$RHWP_SHA256" \
	&& curl -fsSL -o /tmp/rhwp.tgz "$RHWP_URL" \
	&& echo "$RHWP_SHA256  /tmp/rhwp.tgz" | sha256sum -c - \
	&& tar -xzf /tmp/rhwp.tgz -C /tmp \
	&& mv /tmp/rhwp/rhwp /usr/local/bin/rhwp \
	&& chmod 755 /usr/local/bin/rhwp \
	&& rm -rf /tmp/rhwp /tmp/rhwp.tgz
COPY --from=build /out/hwpxbridge /usr/local/bin/hwpxbridge
USER 65532:65532
ENV RHWP_BIN=/usr/local/bin/rhwp \
	AUTH_MODE=iam \
	PORT=8080
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/hwpxbridge", "serve"]
