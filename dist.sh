#!/bin/bash
set -e

echo "Building frontend..."
cd web && npm run build && cd ..

echo "Building application..."
go build -o pandaTO-gacha-bot.exe .

echo "Creating distribution directory..."
rm -rf dist
mkdir -p dist

echo "Copying files..."
cp pandaTO-gacha-bot.exe dist/
cp credentials.example dist/credentials
cp README_dist.txt dist/README.txt

echo ""
echo "=== Distribution package created in dist/ ==="
ls -la dist/
