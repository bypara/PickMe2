FROM golang:1.26-alpine AS plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
FROM bufbuild/buf:1.76.0
COPY --from=plugins /go/bin/protoc-gen-go /usr/local/bin/
WORKDIR /workspace
