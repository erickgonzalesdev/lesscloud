FROM golang:1.27.5 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/lesscloud .

FROM debian:bookworm-slim

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=build /src/public ./public
COPY --from=build /src/design ./design
COPY --from=build /src/storage/apps.json ./storage/apps.json
COPY --from=build /out/lesscloud /app/lesscloud
COPY scripts/railway-start.sh /app/start
RUN chmod +x /app/start \
	&& test -f /app/public/static/css/base.css \
	&& test -f /app/public/static/css/panel.css \
	&& test -f /app/public/static/js/htmx.min.js \
	&& test -f /app/storage/apps.json

ENV SERVER_HOST=0.0.0.0

EXPOSE 8080
CMD ["/app/start"]
