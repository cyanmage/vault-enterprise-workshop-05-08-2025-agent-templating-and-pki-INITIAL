#!/bin/bash

echo "Executing copy-key script"

# Declare files as variables
input_file="pki-cert.pem"
output_file="private-key.pem"
app_key_file="/opt/vcdl/files/prod-app/key.pem"
app_cert_file="/opt/vcdl/files/prod-app/cert.pem"

# Create key file
touch private-key.pem

# Move private key to a separate file
sed -n '/^-----BEGIN RSA PRIVATE KEY-----$/,/^-----END RSA PRIVATE KEY-----$/p' "$input_file" > "$output_file"
sed -i '/^-----BEGIN RSA PRIVATE KEY-----$/,/^-----END RSA PRIVATE KEY-----$/d' "$input_file"

# Remove blank spaces at top of cert file
sed -i '/./,$!d' "$input_file"

# Copy over files from the int_agent directory to the int-app directory
cp "$output_file" "$app_key_file"
cp "$input_file" "$app_cert_file"