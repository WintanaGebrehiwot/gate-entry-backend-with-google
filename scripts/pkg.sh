#!/bin/bash

# Configuration
IMAGE_NAME="gate-entry-backend-app"
# Target subfolder in Documents
DEST_DIR="$HOME/Documents/Gate Entry Docker Images"
TIMESTAMP=$(date +"%Y-%m-%d_%H-%M-%S")
FILENAME="gate-api-$TIMESTAMP.tar"

# Create destination directory if it doesn't exist
mkdir -p "$DEST_DIR"

echo "🚀 Building latest image: $IMAGE_NAME..."

# 1. Build the latest image (ensure changes are captured)
docker compose build

# 2. Export the image to the specific Documents folder
echo "📦 Exporting to: $DEST_DIR/$FILENAME"
docker save -o "$DEST_DIR/$FILENAME" $IMAGE_NAME

if [ $? -eq 0 ]; then
    echo "------------------------------------------------"
    echo "✅ Success! File created in Documents."
    echo "📂 Folder: $DEST_DIR"
    echo "📄 File:   $FILENAME"
    echo "📏 Size:   $(du -h "$DEST_DIR/$FILENAME" | cut -f1)"
    echo "------------------------------------------------"
else
    echo "❌ Error: Export failed. Check if Docker is running."
    exit 1
fi