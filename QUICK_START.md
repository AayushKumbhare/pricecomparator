# 🚀 Quick Start Guide - Price Comparison Chrome Extension

## ⚡ Get Running in 5 Minutes

### 1. Start Your Backend (2 min)
```bash
# Make sure Redis is running
brew services start redis  # macOS
# or redis-server          # Linux/Windows

# Start Go server
go run main.go
```

**Expected Output:**
```
Starting server on port :8080
API endpoints:
  GET /api/products/{productName}
  GET /api/products/{productName}/cheapest
  GET /health
Open http://localhost:8080 in your browser
```

### 2. Test Backend (1 min)
Open browser: `http://localhost:8080/health`
Should see: `{"status":"healthy"}`

### 3. Install Chrome Extension (2 min)
1. Open Chrome → `chrome://extensions/`
2. Enable **Developer Mode** (toggle top-right)
3. Click **"Load unpacked"**
4. Select the `chrome-extension/` folder
5. Pin the extension to toolbar

### 4. Start Comparing Prices! 🎯
- Click the 💰 extension icon
- Type product name (e.g., "iPhone 15")
- Click Search
- Compare prices across stores!

## 🔧 What You Just Built

✅ **Go Backend API** - Handles product searches and caching  
✅ **Chrome Extension** - Beautiful UI for price comparison  
✅ **Multi-Store Search** - Google Shopping, Walmart, eBay  
✅ **Smart Caching** - Redis-powered instant results  
✅ **Floating Button** - Appears on e-commerce sites  

## 🎯 Next Steps

- **Add your SERP API key** to `.env` file
- **Customize the extension** colors and features
- **Deploy to production** when ready
- **Add more stores** to the backend

## 🆘 Need Help?

- **Backend issues**: Check `test_backend.sh`
- **Extension issues**: Check Chrome DevTools console
- **Full guide**: See `chrome-extension/README.md`

---

**🎉 You're all set! Start saving money on your next purchase! 💰**
