# Price Comparison Tool - Chrome Extension

A powerful Chrome extension that compares product prices across multiple e-commerce platforms including Google Shopping, Walmart, and eBay.

## 🚀 Features

- **Multi-Platform Price Comparison**: Search across Google Shopping, Walmart, and eBay simultaneously
- **Smart Caching**: Redis-powered caching for instant results on repeat searches
- **Beautiful UI**: Modern, responsive design with smooth animations
- **Floating Button**: Appears on e-commerce sites for quick price comparison
- **Context Menu Integration**: Right-click on any text to compare prices
- **Real-time Results**: Live price data from multiple sources

## 📋 Prerequisites

Before installing the Chrome extension, you need:

1. **Go Backend Running**: Your Go server must be running on `http://localhost:8080`
2. **Redis Server**: Redis must be running for caching functionality
3. **SERP API Key**: Configure your SERP API key in the environment

## 🔧 Installation Steps

### Step 1: Start Your Go Backend

```bash
# Navigate to your project directory
cd /path/to/your/ecommerce_proj

# Install dependencies
go mod tidy

# Start Redis (if not already running)
brew services start redis  # macOS
# or
redis-server              # Linux/Windows

# Start the Go server
go run main.go
```

You should see output like:
```
Starting server on port :8080
API endpoints:
  GET /api/products/{productName}
  GET /api/products/{productName}/cheapest
  GET /health
Open http://localhost:8080 in your browser
```

### Step 2: Test Your Backend

Open your browser and visit: `http://localhost:8080/health`

You should see: `{"status":"healthy"}`

### Step 3: Install the Chrome Extension

1. **Open Chrome** and navigate to `chrome://extensions/`
2. **Enable Developer Mode** (toggle in top-right corner)
3. **Click "Load unpacked"**
4. **Select the `chrome-extension` folder** from your project
5. **The extension should now appear** in your extensions list

### Step 4: Pin the Extension

1. Click the **puzzle piece icon** in Chrome's toolbar
2. Find "Price Comparison Tool" in the dropdown
3. Click the **pin icon** to keep it visible

## 🎯 How to Use

### Basic Usage

1. **Click the extension icon** (💰) in your Chrome toolbar
2. **Enter a product name** (e.g., "iPhone 15 Pro", "Nike running shoes")
3. **Click Search** or press Enter
4. **View results** from multiple stores
5. **Click "View Product"** to visit the store with the best price

### Advanced Features

#### Floating Button on E-commerce Sites
- Visit any e-commerce site (Amazon, Walmart, eBay, etc.)
- A floating "💰 Compare Prices" button will appear
- Click it to compare prices for products on that page

#### Context Menu
- **Right-click on any text** on any webpage
- Select "Compare Prices" from the context menu
- The extension will search for that product

#### Keyboard Shortcuts
- **Enter key** in the search box triggers search
- **Tab navigation** for accessibility

## 🛠️ Troubleshooting

### Extension Not Working?

1. **Check Backend Status**:
   - Visit `http://localhost:8080/health`
   - Should return `{"status":"healthy"}`

2. **Check Redis Connection**:
   - Ensure Redis is running: `redis-cli ping`
   - Should return `PONG`

3. **Check API Key**:
   - Verify your SERP API key is set in environment
   - Check Go server logs for API errors

4. **Extension Errors**:
   - Right-click extension icon → "Inspect popup"
   - Check Console tab for error messages

### Common Issues

#### "Connection Failed" Error
- Backend server not running
- Wrong port number
- Firewall blocking connection

#### "No Products Found" Error
- Invalid SERP API key
- API rate limits exceeded
- Product name too generic

#### Extension Not Loading
- Check manifest.json syntax
- Ensure all files are in correct locations
- Reload extension in Chrome

## 🔒 Security Notes

- **Local Development Only**: This extension is configured for local development
- **CORS Enabled**: Backend allows all origins for development
- **API Key Protection**: Keep your SERP API key secure
- **Production Deployment**: Update host permissions for production use

## 🚀 Production Deployment

When ready to deploy:

1. **Deploy Go Backend** to cloud service (Google Cloud Run, Heroku, etc.)
2. **Update Extension**:
   - Change `API_BASE_URL` in `popup.js`
   - Update `host_permissions` in `manifest.json`
   - Create proper icon files (PNG format)
3. **Publish to Chrome Web Store** (optional)

## 📁 File Structure

```
chrome-extension/
├── manifest.json          # Extension configuration
├── popup/
│   ├── popup.html        # Main popup interface
│   ├── popup.css         # Styling
│   └── popup.js          # Popup functionality
├── content/
│   └── content.js        # Page integration script
├── background/
│   └── background.js     # Background service worker
├── icons/                # Extension icons (PNG format)
│   ├── icon16.png
│   ├── icon48.png
│   └── icon128.png
├── welcome.html          # Installation welcome page
└── README.md             # This file
```

## 🎨 Customization

### Changing Colors
Edit `popup.css` to modify the color scheme:
- Primary: `#667eea` (blue)
- Secondary: `#764ba2` (purple)
- Success: `#27ae60` (green)

### Adding More Stores
1. Update Go backend to include new sources
2. Modify `fetchFromAPI` function in `main.go`
3. Add new client functions in `pkg/client/serp_client.go`

### Modifying UI
- Edit `popup.html` for structure changes
- Modify `popup.css` for styling
- Update `popup.js` for functionality

## 📞 Support

If you encounter issues:

1. **Check the troubleshooting section** above
2. **Review Chrome DevTools console** for error messages
3. **Verify backend logs** for API issues
4. **Test API endpoints** directly in browser

## 🎉 Success!

Once everything is working, you'll have a powerful price comparison tool that:
- Saves you money on purchases
- Provides instant price comparisons
- Works seamlessly across all websites
- Integrates with your existing Go backend

Happy shopping and price comparing! 🛒💰
