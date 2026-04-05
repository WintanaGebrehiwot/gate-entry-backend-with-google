# Device Entry/Exit Management System (Offline Image Sharing)

This guide explains how to pack the **Gate Entry Backend** into a single image file, copy it to a physical flash drive, and how your team members can load and run it without needing to rebuild or download dependencies.

## 📦 Creating the Shared Image File

Follow these steps to generate the compressed Docker image file on your machine.

### 1. Build the Latest Image
First, ensure you have the absolute latest version of the code built into a Docker image locally. Run this command from the root of your project:

```bash
docker build -t gate_entry_backend_app:latest .
```
*(Note: If you have a `.dockerignore` file, ensure `internal/models/models.go` is **not** ignored, otherwise the build will fail.)*

### 2. Save the Image to a File
We will use `docker save` to export the image from Docker's internal storage into a compressed tarball (`.tar`) located directly in your current project directory.

```bash
docker save gate_entry_backend_app:latest | gzip > ./gate_entry_backend_image.tar.gz
```

### 3. Move to Flash Drive
The file `gate_entry_backend_image.tar.gz` is now in your project directory. 
1.  Locate the file using your file explorer.
2.  Copy or move this file onto your formatted flash drive.

---

## 🛠️ Team Usage (Running the Shared Image)

This section is for your team members receiving the flash drive. They need to have Docker Desktop or Docker Engine installed.

### 1. Set Up the Project Folder
Team members do not need your complete source code, but they **must** have your `.env` file and `docker-compose.yaml` file to run the system correctly.

1.  **Create a folder** on your machine (e.g., `C:\Work\gate_entry_run`).
2.  **Insert the flash drive.**
3.  **Copy** the `gate_entry_backend_image.tar.gz` file into your new folder.
4.  **Create** your `.env` file in that folder with these credentials:
    ```env
    # Database
    DB_HOST=db
    DB_PORT=5432
    DB_USER=admin
    DB_PASSWORD=gate_password_123
    DB_NAME=gate_entry_db

    # Application
    APP_PORT=8080
    ```
5.  **Create** a `docker-compose.yaml` file in that folder with the contents below. *This configuration is specific for running a pre-loaded image:*

    ```yaml
    services:
      db:
        image: postgres:latest
        container_name: gate_entry_db
        restart: always
        environment:
          POSTGRES_USER: ${DB_USER}
          POSTGRES_PASSWORD: ${DB_PASSWORD}
          POSTGRES_DB: ${DB_NAME}
        ports:
          - "5431:5432"
        volumes:
          - gate_entry_pgdata:/var/lib/postgresql/
        healthcheck:
          test: ["CMD-SHELL", "pg_isready -U ${DB_USER} -d ${DB_NAME}"]
          interval: 5s
          timeout: 5s
          retries: 5
        networks:
          - gate_entry_net

      app:
        image: gate_entry_backend_app:latest # <--- Crucial: Uses the pre-loaded image name
        container_name: gate_entry_app
        ports:
          - "${APP_PORT}:${APP_PORT}"
        env_file:
          - .env
        depends_on:
          db:
            condition: service_healthy
        networks:
          - gate_entry_net

    volumes:
      gate_entry_pgdata:

    networks:
      gate_entry_net:
        driver: bridge
    ```

### 2. Load the Image
Open your terminal inside your new run folder (e.g., `C:\Work\gate_entry_run`) and import the image file into your Docker engine:

```bash
docker load -i gate_entry_backend_image.tar.gz
```
*(After this completes, you can verify the image is loaded by running `docker images` and looking for `gate_entry_backend_app`).*

### 3. Launch the System
Now, start the database and the application together. The app will use the image you just loaded, and GORM will automatically migrate the Postgres schema.

```bash
docker compose up
```

### 4. Verify
Open your browser and visit: [http://localhost:8080/health](http://localhost:8080/health). You should see the operational message, confirming the system is running successfully from the offline image.