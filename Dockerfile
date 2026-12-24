FROM golang:1.26-alpine AS build
WORKDIR /src
COPY tool/go.mod tool/go.sum ./
RUN go mod download
COPY tool/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /simline .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && mkdir /data && chown 99:100 /data
COPY --from=build /simline /usr/local/bin/simline
COPY LICENSE THIRD_PARTY.md /usr/share/simline/
# nobody:users, the owner of the folders on Unraid
USER 99:100
ENV SIMLINE_DATA=/data SIMLINE_PORT=3345 TZ=Europe/Berlin
VOLUME /data
EXPOSE 3345
HEALTHCHECK --interval=60s --timeout=6s --start-period=30s CMD ["simline", "-health"]
ENTRYPOINT ["simline", "-server"]
# Unraid shows these for containers made without the template, too.
LABEL net.unraid.docker.icon="https://raw.githubusercontent.com/Drakner-chio/Simline/main/docs/logo/simline.png" \
      net.unraid.docker.webui="http://[IP]:[PORT:3345]/"
