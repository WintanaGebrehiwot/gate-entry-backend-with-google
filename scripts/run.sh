#!/bin/bash

# Configuration
SOURCE_DIR="$HOME/Documents/Gate Entry Docker Images"

echo "🔍 Scanning for latest backup in: $SOURCE_DIR"

# 1. Find the newest .tar file in that folder by modification time
LATEST_FILE=$(ls -t "$SOURCE_DIR"/gate-api-*.tar 2>/dev/null | head -n 1)

if [ -z "$LATEST_FILE" ]; then
    echo "❌ Error: No .tar images found in '$SOURCE_DIR'"
    exit 1
fi

echo "✨ Latest version found: $(basename "$LATEST_FILE")"

# 2. Load the image into Docker's local library
echo "📥 Loading image into Docker..."
docker load -i "$LATEST_FILE"

# 3. Start the containers using the loaded image
if [ $? -eq 0 ]; then
    echo "🚀 Starting System (API + DB)..."
    docker compose up -d
    echo "✅ Done! Your backend is now running."
else
    echo "❌ Error: Failed to load the image."
    exit 1
fi