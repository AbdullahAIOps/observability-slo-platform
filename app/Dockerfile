# Multi-stage build -> distroless, non-root, static binary.
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/demo-app .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/demo-app /demo-app
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/demo-app"]
