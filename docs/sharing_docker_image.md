# 📦 Portable Deployment (The Tarball Method)

The **Portable Way** (using `.tar` files) is ideal for offline environments, secure air-gapped servers, or simply sending a snapshot of your backend to a teammate over a messaging app like Slack or Telegram. 

Unlike sharing source code, this exports the **compiled, ready-to-run binary and environment** as a single compressed file.

---

## 🛠️ Exporting the Image

### 1. Identify the Image
First, verify your image name and ID. Based on your current build:
```bash
$ docker images
REPOSITORY                TAG       IMAGE ID       CREATED          SIZE
gate-entry-backend-app    latest    fbe72df9f044   13 minutes ago   46.3MB
```

### 2. Export (Save) the Image
Run the following command to "freeze" your application into a physical file:
```bash
docker save -o gate-entry-backend-v1.tar gate-entry-backend-app
```
* **`-o`**: Specifies the output filename (`gate-entry-backend-v1.tar`).
* **`gate-entry-backend-app`**: This is the exact repository name from your `docker images` list.

---

## 🚚 How to Share and Run on a New Machine

Once you have the `.tar` file, follow these steps to deploy it on another computer that has Docker installed.

### Step 1: Transfer the File
Send the `gate-entry-backend-v1.tar` file to the destination machine via USB, Cloud Drive, or SFTP.

### Step 2: Load the Image
On the new machine's terminal, navigate to the folder containing the file and run:
```bash
docker load -i gate-entry-backend-v1.tar
```
*This injects the image into the local Docker library. You can verify it by running `docker images`.*

### Step 3: Run the Stack
To run the full system (API + Database), you still need your `docker-compose.yaml` and `.env` files on the new machine. 

**Start the containers:**
```bash
docker compose up -d
```
*Because the image `gate-entry-backend-app` is already loaded in the local library, Docker Compose will skip the build step and start the container immediately.*

---

## ⚠️ Important Considerations

| Factor | Description |
| :--- | :--- |
| **File Size** | Your image is optimized at **46.3MB** (great job using a multi-stage build!), making it very easy to share. |
| **CPU Architecture** | **Crucial:** If you built this on an **Apple M3 (ARM)**, it will not run on a **Windows/Linux Intel (x86)** machine unless you performed a cross-platform build. |
| **Data Persistence** | The `.tar` file contains the **Application code**, not the **Database records**. New machines will start with a fresh, empty database unless you also export a DB dump. |

---
