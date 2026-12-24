FROM golang:1.23-alpine AS build
WORKDIR /src
COPY . .
RUN go mod download && CGO_ENABLED=0 go build -mod=mod -o /seo .
FROM alpine:3.22
COPY --from=build /seo /usr/local/bin/seo
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/seo"]
