FROM golang:1.23-alpine AS build
WORKDIR /src
COPY main.go .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /demo-backend main.go

FROM scratch
COPY --from=build /demo-backend /demo-backend
ENV SERVICE_KIND=api
ENV PORT=8081
EXPOSE 8081
ENTRYPOINT ["/demo-backend"]
