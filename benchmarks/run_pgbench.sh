#!/bin/bash
set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== PostgreSQL pgbench Benchmark ===${NC}"
echo ""

# Configuration
CONTAINER_NAME="querator-pgbench"
POSTGRES_PASSWORD="postgres"
POSTGRES_DB="querator_test"
RESULTS_DIR="benchmark_results"

# Benchmark parameters
DURATION=30
CLIENTS=1

echo -e "${YELLOW}Starting PostgreSQL container...${NC}"
# Start PostgreSQL container
docker run -d \
    --name ${CONTAINER_NAME} \
    --rm \
    -e POSTGRES_PASSWORD=${POSTGRES_PASSWORD} \
    -e POSTGRES_DB=${POSTGRES_DB} \
    -p 5433:5432 \
    postgres:16-alpine

# Wait for PostgreSQL to be ready
echo -e "${YELLOW}Waiting for PostgreSQL to be ready...${NC}"
sleep 5

# Function to run psql command
run_psql() {
    docker exec -i ${CONTAINER_NAME} psql -U postgres -d ${POSTGRES_DB} "$@"
}

# Function to run pgbench
run_pgbench() {
    local test_name=$1
    local script_file=$2
    local clients=${3:-1}

    echo -e "\n${GREEN}Running: ${test_name}${NC}"
    echo -e "${YELLOW}  Duration: ${DURATION}s, Clients: ${clients}${NC}"

    docker exec -i ${CONTAINER_NAME} pgbench \
        -U postgres \
        -d ${POSTGRES_DB} \
        -f /tmp/script.sql \
        -T ${DURATION} \
        -c ${clients} \
        -j ${clients} \
        --progress=10 \
        2>&1 | tee -a ${RESULTS_DIR}/pgbench_${test_name}.log
}

# Create results directory
mkdir -p ${RESULTS_DIR}

# Setup database schema
echo -e "\n${YELLOW}Setting up database schema...${NC}"
run_psql < pgbench_setup.sql

# Test 1: Workflow (Produce -> Lease -> Complete)
echo -e "\n${BLUE}=== Test 1: Full Workflow Cycle ===${NC}"
docker cp pgbench_workflow.sql ${CONTAINER_NAME}:/tmp/script.sql
run_pgbench "workflow" "pgbench_workflow.sql" 1

# Test 2: Batch Produce (INSERT batch=10)
echo -e "\n${BLUE}=== Test 2: Batch INSERT (batch=10) ===${NC}"
# Reset table
run_psql -c "TRUNCATE pgbench_items;"
run_psql < pgbench_setup.sql
docker cp pgbench_produce_batch10.sql ${CONTAINER_NAME}:/tmp/script.sql
run_pgbench "produce_batch10" "pgbench_produce_batch10.sql" 1

# Test 3: Check table statistics
echo -e "\n${YELLOW}Final table statistics:${NC}"
run_psql -c "SELECT COUNT(*) as total_items,
       COUNT(*) FILTER (WHERE is_leased) as leased,
       COUNT(*) FILTER (WHERE NOT is_leased) as available
FROM pgbench_items;"

# Cleanup
echo -e "\n${YELLOW}Stopping PostgreSQL container...${NC}"
docker stop ${CONTAINER_NAME} > /dev/null 2>&1 || true

echo -e "\n${GREEN}=== Benchmark Complete ===${NC}"
echo -e "Results saved to ${RESULTS_DIR}/pgbench_*.log"
