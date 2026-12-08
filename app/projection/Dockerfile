FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY app ./app
RUN CGO_ENABLED=0 go build -o /out/projection ./app/projection/cmd/projection

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/projection /projection
EXPOSE 8083
ENTRYPOINT ["/projection"]
