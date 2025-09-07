FROM golang:1.22.4

ARG DB_MIGRATION_TAG=""

RUN apt update

# Start GRPC
RUN apt -y install protobuf-compiler
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.1
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.4.0
# End GRPC

# Start Migrations
RUN go install -tags "${DB_MIGRATION_TAG}" github.com/golang-migrate/migrate/v4/cmd/migrate@v4.17.1
# End Migrations

RUN export PATH="$PATH:$(go env GOPATH)/bin"

ENTRYPOINT ["bash"]