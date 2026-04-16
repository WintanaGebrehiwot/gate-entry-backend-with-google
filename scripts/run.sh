#!/bin/bash

# Configuration
SOURCE_DIR="$HOME/Documents/Gate Entry Docker Images"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Load .env for image name (if present)
if [ -f "$SCRIPT_DIR/.env" ]; then
    while IFS= read -r line || [ -n "$line" ]; do
        line="${line//$'\r'/}"
        [[ "$line" =~ ^#.*$ ]] && continue
        [[ -z "$line" ]] && continue
        export "$line"
    done < "$SCRIPT_DIR/.env"
fi

# Image name expected by docker-compose.yml (override via DOCKER_IMAGE in .env)
IMAGE_NAME="${DOCKER_IMAGE:-gate-entry-backend-app:latest}"

echo "🔍 Scanning for latest image in: $SOURCE_DIR"

# 1. Find the newest .tar file in that folder by modification time
LATEST_FILE=$(ls -t "$SOURCE_DIR"/gate-api-*.tar 2>/dev/null | head -n 1)

if [ -z "$LATEST_FILE" ]; then
    echo "❌ Error: No .tar images found in '$SOURCE_DIR'"
    exit 1
fi

echo "✨ Latest version found: $(basename "$LATEST_FILE")"

# 2. Stop and remove containers
echo "🛑 Stopping and removing containers..."
if ! docker compose down; then
    echo "❌ Error: Failed to stop containers."
    exit 1
fi

# 3. Remove the existing image (if present)
echo "🗑️  Removing existing image: $IMAGE_NAME"
if docker rmi "$IMAGE_NAME" 2>/dev/null; then
    echo "✅ Removed old image."
else
    echo "⚠️  Image $IMAGE_NAME not found or could not be removed (continuing)."
fi

# 4. Load the new image
echo "📥 Loading image into Docker..."
if ! docker load -i "$LATEST_FILE"; then
    echo "❌ Error: Failed to load the Docker image."
    exit 1
fi

# Optional: retag if needed (uncomment if necessary)
# LOADED_IMAGE=$(docker images --format "{{.Repository}}:{{.Tag}}" | head -1)
# if [ "$LOADED_IMAGE" != "$IMAGE_NAME" ]; then
#     docker tag "$LOADED_IMAGE" "$IMAGE_NAME"
#     docker rmi "$LOADED_IMAGE" 2>/dev/null
# fi

# 5. Start the containers using the loaded image
echo "🚀 Starting System (API + DB)..."
if ! docker compose up -d; then
    echo "❌ Error: Failed to start containers."
    exit 1
fi

echo "✅ Done! Your backend is now running at http://localhost:8080"