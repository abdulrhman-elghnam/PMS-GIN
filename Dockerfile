FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
COPY source source
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /server ./source

FROM alpine:3.25
RUN adduser -D -H app
WORKDIR /app
RUN install -d -o app -g app source/storage
COPY --from=build /server .
USER app
EXPOSE 8080
CMD ["./server"]
