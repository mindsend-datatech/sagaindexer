#!/bin/bash
# Script to generate Protobuf code using Docker to avoid local dependencies.

set -e

# Base directory
BASE_DIR=$(pwd)
PROTO_DIR="shared/proto"
GEN_DIR="gen/proto"

echo "Creating generation directories..."
mkdir -p $GEN_DIR/tracker/v1 $GEN_DIR/analytics/v1 $GEN_DIR/auth/v1

echo "Generating Protobuf files using Docker..."

# Use rvolosatovs/protoc as it includes Go and gRPC plugins
PROTOC_IMAGE="rvolosatovs/protoc:4.1.0"

generate_proto() {
    local service=$1
    echo "  -> Generating $service..."
    docker run --rm \
        -v "$BASE_DIR:/workspace" \
        -w /workspace \
        $PROTOC_IMAGE \
        --proto_path=$PROTO_DIR/$service/v1 \
        --go_out=$GEN_DIR/$service/v1 --go_opt=paths=source_relative \
        --go-grpc_out=$GEN_DIR/$service/v1 --go-grpc_opt=paths=source_relative \
        $service.proto
}

generate_proto "tracker"
generate_proto "analytics"
generate_proto "auth"

echo "✅ Protobuf generation complete!"
