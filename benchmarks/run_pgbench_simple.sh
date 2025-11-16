#!/bin/bash
set -e

GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${BLUE}=== PostgreSQL Direct Benchmark (pgbench) ===${NC}"
echo ""

CONTAINER_NAME="querator-pgbench-simple"
POSTGRES_PASSWORD="postgres"
POSTGRES_DB="querator_test"
RESULTS_DIR="benchmark_results"
DURATION=30

echo -e "${YELLOW}Starting PostgreSQL container (default config)...${NC}"
docker run -d \
    --name ${CONTAINER_NAME} \
    --rm \
    -e POSTGRES_PASSWORD=${POSTGRES_PASSWORD} \
    -e POSTGRES_DB=${POSTGRES_DB} \
    -p 5433:5432 \
    postgres:16-alpine

echo -e "${YELLOW}Waiting for PostgreSQL to be ready...${NC}"
sleep 5

# Function to run psql command
run_psql() {
    docker exec -i ${CONTAINER_NAME} psql -U postgres -d ${POSTGRES_DB} "$@"
}

mkdir -p ${RESULTS_DIR}

# Setup database schema
echo -e "\n${YELLOW}Setting up database schema...${NC}"
run_psql < pgbench_setup.sql

# Test 1: Simple INSERT (1KB payload)
echo -e "\n${BLUE}=== Test 1: Simple INSERT (1KB payload) ===${NC}"
echo -e "${YELLOW}Duration: ${DURATION}s${NC}"
docker cp pgbench_insert_simple.sql ${CONTAINER_NAME}:/tmp/script.sql
docker exec ${CONTAINER_NAME} pgbench \
    -U postgres \
    -d ${POSTGRES_DB} \
    -f /tmp/script.sql \
    -T ${DURATION} \
    -c 1 \
    -j 1 \
    --no-vacuum \
    2>&1 | tee ${RESULTS_DIR}/pgbench_insert_simple.log

# Extract key metrics
echo -e "\n${GREEN}=== Summary ===${NC}"
TPS=$(grep "^tps = " ${RESULTS_DIR}/pgbench_insert_simple.log | tail -1 | awk '{print $3}')
LATENCY=$(grep "^latency average" ${RESULTS_DIR}/pgbench_insert_simple.log | tail -1 | awk '{print $4}')

echo -e "${GREEN}Transactions per second: ${TPS}${NC}"
echo -e "${GREEN}Average latency: ${LATENCY} ms${NC}"
echo -e "${GREEN}Items per second (1 item per txn): ${TPS}${NC}"

echo -e "\n${YELLOW}Table statistics:${NC}"
run_psql -c "SELECT COUNT(*) as total_items,
       COUNT(*) FILTER (WHERE is_leased) as leased,
       COUNT(*) FILTER (WHERE NOT is_leased) as available
FROM pgbench_items;"

# Cleanup
echo -e "\n${YELLOW}Stopping PostgreSQL container...${NC}"
docker stop ${CONTAINER_NAME} > /dev/null 2>&1 || true

echo -e "\n${GREEN}=== Benchmark Complete ===${NC}"
echo -e "Results saved to ${RESULTS_DIR}/pgbench_insert_simple.log"
