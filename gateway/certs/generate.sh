#!/bin/bash
# Generate mTLS certificates for internal service communication
set -e

CERTS_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$CERTS_DIR"

# Certificate validity (days)
DAYS=365

# Generate CA private key and certificate
echo "Generating CA certificate..."
openssl genrsa -out ca.key 4096
openssl req -new -x509 -days $DAYS -key ca.key -out ca.crt \
    -subj "/C=BR/ST=SP/L=Piracicaba/O=SagaIndexer/CN=SagaIndexer CA"

# Function to generate service certificate
generate_service_cert() {
    local SERVICE=$1
    echo "Generating certificate for $SERVICE..."

    # Generate private key
    openssl genrsa -out "${SERVICE}.key" 2048

    # Generate CSR
    openssl req -new -key "${SERVICE}.key" -out "${SERVICE}.csr" \
        -subj "/C=BR/ST=SP/L=Piracicaba/O=SagaIndexer/CN=${SERVICE}"

    # Create extensions file for SAN
    cat > "${SERVICE}.ext" << EOF
authorityKeyIdentifier=keyid,issuer
basicConstraints=CA:FALSE
keyUsage = digitalSignature, nonRepudiation, keyEncipherment, dataEncipherment
subjectAltName = @alt_names

[alt_names]
DNS.1 = ${SERVICE}
DNS.2 = localhost
DNS.3 = *.sagaindexer.local
IP.1 = 127.0.0.1
EOF

    # Sign certificate with CA
    openssl x509 -req -in "${SERVICE}.csr" -CA ca.crt -CAkey ca.key \
        -CAcreateserial -out "${SERVICE}.crt" -days $DAYS \
        -extfile "${SERVICE}.ext"

    # Cleanup
    rm "${SERVICE}.csr" "${SERVICE}.ext"

    echo "Generated ${SERVICE}.crt and ${SERVICE}.key"
}

# Generate certificates for each service
generate_service_cert "gateway"
generate_service_cert "tracker"
generate_service_cert "analytics"
generate_service_cert "auth"

# Set permissions
chmod 600 *.key
chmod 644 *.crt

echo ""
echo "Certificate generation complete!"
echo "Files generated:"
ls -la *.crt *.key
