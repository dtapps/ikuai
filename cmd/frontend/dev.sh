#!/bin/bash

echo "Step 1: Clear Libs..."
rm -rf ../backend/static/libs/*

echo "Step 2: Copying jQuery..."
cp -r node_modules/jquery/dist/ ../backend/static/libs/jquery/

echo "Step 3: Copying htmx..."
cp -r node_modules/htmx.org/dist/ ../backend/static/libs/htmx/

echo "Step 4: Running TailwindCSS..."
pnpm tailwindcss -i ./css/input.css -o ../backend/static/css/style.css --watch --poll --verbose
