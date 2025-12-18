#!/bin/bash

echo "Building for ARM64..."
GOOS=linux GOARCH=arm64 go build -o modbusmqtt_arm64 .

echo "Building for AMD64..."
GOOS=linux GOARCH=amd64 go build -o modbusmqtt_amd64 .

echo "Build complete!"
ls -la modbusmqtt_*