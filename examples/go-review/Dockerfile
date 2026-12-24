FROM --platform=$BUILDPLATFORM golang:1.27.1 AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN go test ./...
ARG TARGETOS
ARG TARGETARCH
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -buildvcs=false -o /out/review ./cmd/review

FROM scratch
COPY --from=build /out/review /review
USER 65532:65532
ENV REVIEW_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/review"]
