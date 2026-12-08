FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY app ./app
RUN CGO_ENABLED=0 go build -o /out/bff ./app/bff/cmd/bff

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/bff /bff
EXPOSE 8081
ENTRYPOINT ["/bff"]
