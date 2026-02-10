#!/bin/bash

set -e

echo "🎨 Setting up Workflow Manager UI..."
echo ""

# Check if npm is installed
if ! command -v npm &> /dev/null; then
    echo "❌ npm not found. Please install Node.js and npm first."
    exit 1
fi

echo "📦 Installing dependencies..."
npm install

echo "📦 Installing additional dependencies..."
npm install -D tailwindcss-animate

echo ""
echo "✅ Setup complete!"
echo ""
echo "To start the development server:"
echo "  cd web"
echo "  npm run dev"
echo ""
echo "The UI will be available at: http://localhost:5173"
echo ""
