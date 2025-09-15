#!/bin/bash

echo "🧪 Testing Price Comparison Backend"
echo "=================================="

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go first."
    exit 1
fi

# Check if Redis is running
if ! redis-cli ping &> /dev/null; then
    echo "❌ Redis is not running. Please start Redis first:"
    echo "   brew services start redis  # macOS"
    echo "   redis-server               # Linux/Windows"
    exit 1
fi

echo "✅ Go is installed"
echo "✅ Redis is running"

# Build the project
echo "🔨 Building project..."
if go build -o ecommerce_proj main.go; then
    echo "✅ Build successful"
else
    echo "❌ Build failed"
    exit 1
fi

# Check if .env file exists
if [ ! -f .env ]; then
    echo "⚠️  .env file not found. Creating template..."
    echo "SERP_API_KEY=your_serp_api_key_here" > .env
    echo "📝 Please edit .env file and add your actual SERP API key"
fi

echo ""
echo "🚀 To start the backend server:"
echo "   go run main.go"
echo ""
echo "🌐 Then test the API:"
echo "   curl http://localhost:8080/health"
echo ""
echo "📱 Install the Chrome extension from the chrome-extension/ folder"
echo ""
echo "🎯 Happy price comparing! 💰"
