FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -o /server ./cmd/${SERVICE}

FROM alpine:3.22
COPY --from=build /server /server
USER 1000
ENTRYPOINT ["/server"]
