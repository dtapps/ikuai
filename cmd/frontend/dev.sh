#!/bin/bash

echo "Step 1: Clear Libs..."
rm -rf ../backend/static/libs/*

echo "Step 2: Copying htmx..."
cp -r node_modules/htmx.org/dist/ ../backend/static/libs/htmx/

echo "Step 3: Running TailwindCSS..."
pnpm tailwindcss -i ./css/input.css -o ../backend/static/css/style.css --watch --poll --verbose
