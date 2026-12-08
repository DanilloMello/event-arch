FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY app ./app
RUN CGO_ENABLED=0 go build -o /out/integration ./app/integration/cmd/integration

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/integration /integration
EXPOSE 8082
ENTRYPOINT ["/integration"]
