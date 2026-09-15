FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/pingaccess-emulator ./cmd/pingaccess-emulator

FROM alpine:3.21
RUN addgroup -S emulator && adduser -S -G emulator emulator
COPY --from=build /out/pingaccess-emulator /usr/local/bin/pingaccess-emulator
USER emulator
EXPOSE 9000
ENTRYPOINT ["pingaccess-emulator"]

