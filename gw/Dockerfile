FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /llmgw .

FROM alpine:3.22
COPY --from=build /llmgw /usr/local/bin/llmgw
ENV GIN_MODE=release
EXPOSE 8080
ENTRYPOINT ["llmgw", "-config", "/config/config.yaml"]
