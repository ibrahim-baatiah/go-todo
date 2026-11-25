FROM golang:1.27 AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /todo .

FROM gcr.io/distroless/static:nonroot AS final

COPY --from=build /todo /todo
USER nonroot:nonroot
EXPOSE 3000
ENTRYPOINT [ "/todo" ]