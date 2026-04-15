This is a great way to keep your environment organized. I have updated both scripts to target the specific subfolder `Gate Entry Docker Images` inside your **Documents** directory.

### 📜 1. The Export Script (`pkg.sh`)
This script builds your image and saves it with a timestamp (e.g., `gate-api-2026-04-05_07-00-00.tar`).

```bash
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
```

---

### 📥 2. The Import Script (`run.sh`)
This script looks into that specific folder, finds the most recently created `.tar` file, loads it, and starts your services.

```bash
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
```

---

### 🛠️ Setup Instructions

1.  **Save the files**: Create `pkg.sh` and `run.sh` in your project root.
2.  **Permissions**: Give them permission to run by typing this in your terminal:
    ```bash
    chmod +x pkg.sh run.sh
    ```
3.  **Run**:
    * To back up your work: `./pkg.sh`
    * To restore/run the latest version: `./run.sh`

### 💡 Why this is better:
* **Automatic Folders**: You don't have to manually create the "Gate Entry Docker Images" folder; the script does it for you.
* **Version Control**: By using timestamps, you keep a history of your builds in your Documents folder. If a new build breaks something, you can easily load an older `.tar` file.
* **Space Management**: Since each image is ~46MB, they won't eat up your hard drive too fast, but you can occasionally delete old ones from that folder manually.