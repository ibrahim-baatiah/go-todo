FROM --platform=$BUILDPLATFORM golang:1.27 AS build

ARG TARGETOS
ARG TARGETARCH

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o /todo .

FROM gcr.io/distroless/static:nonroot AS final

COPY --from=build /todo /todo
USER nonroot:nonroot
EXPOSE 3000
ENTRYPOINT [ "/todo" ]