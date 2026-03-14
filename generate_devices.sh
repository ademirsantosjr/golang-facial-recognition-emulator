#!/bin/bash

# Script to generate docker-compose with multiple ControlID device emulators
# Usage: ./generate_devices.sh <number_of_devices> [base_ip]
# Example: ./generate_devices.sh 5 192.168.100

set -e

NUM_DEVICES=${1:-3}
BASE_IP=${2:-192.168.100}
SUBNET=${BASE_IP}.0/24
GATEWAY=${BASE_IP}.1

cat > docker-compose.yml << EOF
version: '3.8'

services:
EOF

for i in $(seq 1 $NUM_DEVICES); do
    DEVICE_ID=$(printf "device%03d" $i)
    IP_ADDR="${BASE_IP}.$((9 + i))"
    
    cat >> docker-compose.yml << EOF
  ${DEVICE_ID}:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: controlid-${DEVICE_ID}
    environment:
      - DEVICE_ID=${DEVICE_ID}
      - PORT=8080
    volumes:
      - ./data/${DEVICE_ID}:/app/data
    networks:
      device_net:
        ipv4_address: ${IP_ADDR}
    command: ["./controlid-api", "-db", "/app/data/controlid.db", "-port", "8080", "-device", "${DEVICE_ID}"]
    restart: unless-stopped

EOF
done

cat >> docker-compose.yml << EOF
networks:
  device_net:
    driver: macvlan
    driver_opts:
      parent: eth0
    ipam:
      config:
        - subnet: ${SUBNET}
          gateway: ${GATEWAY}
EOF

echo "Generated docker-compose.yml with $NUM_DEVICES devices"
echo "IP range: ${BASE_IP}.10 - ${BASE_IP}.$((9 + NUM_DEVICES))"
echo ""
echo "NOTE: Before running, ensure your network interface supports macvlan."
echo "If not, use docker-compose.host.yml instead:"
echo "  docker-compose -f docker-compose.host.yml up -d"
