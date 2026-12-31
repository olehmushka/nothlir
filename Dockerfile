# Image names are complete, because Podman may not know where to look for a short name.
FROM docker.io/library/node:26-slim AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM docker.io/library/golang:1.26-alpine AS server
WORKDIR /server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /nothlir ./cmd/nothlir

FROM docker.io/library/alpine:3.24
COPY --from=server /nothlir /usr/local/bin/nothlir
COPY --from=web /web/dist /srv/web
# Inside a container, 127.0.0.1 is the container itself, so the server must listen on all addresses.
ENV NOTHLIR_ADDRESS=0.0.0.0:8080 NOTHLIR_WEB_DIR=/srv/web
# A number, so that the user does not have to exist in the image. It is not root.
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["nothlir"]
