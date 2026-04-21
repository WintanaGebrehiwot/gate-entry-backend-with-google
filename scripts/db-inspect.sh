#!/usr/bin/env bash

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Load .env for DB credentials (if present)
DB_USER="admin"
DB_NAME="gate_entry_db"
DB_HOST="localhost"
DB_PORT="5432"
CONTAINER_NAME="gate_entry_db"

if [ -f "$SCRIPT_DIR/.env" ]; then
    while IFS= read -r line || [ -n "$line" ]; do
        line="${line//$'\r'/}"
        [[ "$line" =~ ^#.*$ ]] && continue
        [[ -z "$line" ]] && continue
        export "$line"
    done < "$SCRIPT_DIR/.env"
    
    # Override defaults if .env defines them
    DB_USER="${POSTGRES_USER:-$DB_USER}"
    DB_NAME="${POSTGRES_DB:-$DB_NAME}"
    # Optional: if you have DB_HOST/PORT in .env
    DB_HOST="${DB_HOST:-localhost}"
    DB_PORT="${DB_PORT:-5432}"
fi

# Check if container is running
if ! docker ps --format "table {{.Names}}" | grep -q "^$CONTAINER_NAME$"; then
    echo "❌ Error: Container '$CONTAINER_NAME' is not running."
    echo "   Start it with: docker compose up -d"
    exit 1
fi

echo "📊 Connecting to database '$DB_NAME' as user '$DB_USER' inside container '$CONTAINER_NAME'..."
echo ""

# SQL query to list all user-defined tables (excluding PostgreSQL system schemas)
SQL="
SELECT 
    tablename,
    n_live_tup AS estimated_row_count
FROM 
    pg_stat_user_tables
ORDER BY 
    tablename;
"

# Execute via docker exec
echo "📋 Tables and estimated row counts:"
docker exec -it "$CONTAINER_NAME" psql -U "$DB_USER" -d "$DB_NAME" -c "$SQL" 2>/dev/null

if [ $? -ne 0 ]; then
    echo ""
    echo "⚠️  Could not retrieve table list. Trying fallback (exact row count may be slower)..."
    # Fallback: list tables via information_schema and count rows individually
    TABLES=$(docker exec "$CONTAINER_NAME" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename;")
    
    if [ -z "$TABLES" ]; then
        echo "❌ No tables found in the 'public' schema."
        exit 0
    fi
    
    printf "%-30s %s\n" "Table Name" "Row Count"
    printf "%-30s %s\n" "----------" "---------"
    for table in $TABLES; do
        # Trim whitespace
        table=$(echo "$table" | xargs)
        if [ -n "$table" ]; then
            count=$(docker exec "$CONTAINER_NAME" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM \"$table\";" | xargs)
            printf "%-30s %s\n" "$table" "$count"
        fi
    done
fi

echo ""
echo "✅ Done. (Estimated counts from pg_stat_user_tables are approximate; use fallback for exact numbers.)"