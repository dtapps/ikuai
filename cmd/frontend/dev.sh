#!/bin/bash

echo "Step 1: Clear Libs..."
rm -rf ../backend/static/libs/*

echo "Step 2: Copying htmx..."
cp -r node_modules/htmx.org/dist/ ../backend/static/libs/htmx/

echo "Step 3: Copying idiomorph..."
cp -r node_modules/idiomorph/dist/ ../backend/static/libs/idiomorph/

echo "Step 4: Running TailwindCSS..."
pnpm tailwindcss -i ./css/input.css -o ../backend/static/css/style.css --watch --poll --verbose
