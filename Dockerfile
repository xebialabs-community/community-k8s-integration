# Step 1
FROM golang:1.24 AS build

ENV CGO_ENABLED=0

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . ./

RUN go build -ldflags "-s -w" -o /community-release-k8s-integration

# Step 2 - UPX Compression
FROM alpine:3.17 AS compress

RUN apk add upx

COPY --from=build /community-release-k8s-integration /

RUN upx /community-release-k8s-integration

FROM busybox:1.35.0-uclibc as busybox

# Step 3
FROM gcr.io/distroless/static-debian11:nonroot

ARG VERSION
ENV VERSION=$VERSION

ARG BUILD_DATE
ENV BUILD_DATE=$BUILD_DATE

COPY --from=busybox /bin/sh /bin/sh
COPY --from=busybox /bin/kill /bin/kill

COPY --from=compress community-release-k8s-integration /

ENTRYPOINT ["/community-release-k8s-integration"]
