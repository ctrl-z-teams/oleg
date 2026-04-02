#!/bin/bash

echo "Starting Guardian Messenger Frontend..."
echo ""
echo "Backend: localhost:50051"
echo "Checker: localhost:50052"
echo ""

cd "$(dirname "$0")"
./build/bin/frontend-new
