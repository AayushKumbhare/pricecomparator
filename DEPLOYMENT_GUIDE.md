# 🚀 Production Deployment Guide

## 🔒 **Security First - Before You Deploy**

### **1. Protect Your API Keys**
- **NEVER commit API keys to Git**
- **Use environment variables** for all sensitive data
- **Rotate keys regularly** if possible

### **2. Update CORS Settings**
In `main.go`, update the allowed origins:
```go
allowedOrigins := []string{
    "https://yourdomain.com",
    "https://www.yourdomain.com", 
    "chrome-extension://your-extension-id", // Get this from Chrome
}
```

## 🌐 **Deployment Options**

### **Option 1: Google Cloud Run (Recommended) ⭐**

#### **Step 1: Install Google Cloud CLI**
```bash
# macOS
brew install google-cloud-sdk

# Or download from: https://cloud.google.com/sdk/docs/install
```

#### **Step 2: Authenticate and Set Project**
```bash
gcloud auth login
gcloud config set project YOUR_PROJECT_ID
```

#### **Step 3: Enable Required APIs**
```bash
gcloud services enable run.googleapis.com
gcloud services enable cloudbuild.googleapis.com
```

#### **Step 4: Build and Deploy**
```bash
# Build and deploy in one command
gcloud run deploy price-comparison-api \
  --source . \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars ENVIRONMENT=production \
  --set-env-vars SERP_API_KEY=your_actual_key \
  --set-env-vars REDIS_HOST=your_redis_host \
  --set-env-vars REDIS_PASSWORD=your_redis_password
```

#### **Step 5: Get Your URL**
```bash
gcloud run services describe price-comparison-api --region us-central1
```

### **Option 2: Heroku**

#### **Step 1: Install Heroku CLI**
```bash
# macOS
brew install heroku/brew/heroku
```

#### **Step 2: Create App and Deploy**
```bash
heroku create your-price-comparison-app
heroku config:set ENVIRONMENT=production
heroku config:set SERP_API_KEY=your_actual_key
heroku config:set REDIS_HOST=your_redis_host
heroku config:set REDIS_PASSWORD=your_redis_password

# Deploy
git push heroku main
```

### **Option 3: DigitalOcean App Platform**

#### **Step 1: Create App Spec**
Create `app.yaml`:
```yaml
name: price-comparison-api
services:
- name: api
  source_dir: /
  github:
    repo: yourusername/yourrepo
    branch: main
  run_command: ./main
  environment_slug: go
  envs:
  - key: ENVIRONMENT
    value: production
  - key: SERP_API_KEY
    value: your_actual_key
  - key: REDIS_HOST
    value: your_redis_host
  - key: REDIS_PASSWORD
    value: your_redis_password
```

## 🗄️ **Redis Setup for Production**

### **Option 1: Google Cloud Memorystore**
```bash
gcloud redis instances create price-comparison-redis \
  --size=1 \
  --region=us-central1 \
  --redis-version=redis_6_x
```

### **Option 2: Redis Cloud (Free Tier)**
1. Go to [Redis Cloud](https://redis.com/try-free/)
2. Create free account
3. Create database
4. Get connection details

### **Option 3: Upstash Redis**
1. Go to [Upstash](https://upstash.com/)
2. Create free Redis database
3. Get connection string

## 🔧 **Update Chrome Extension for Production**

### **Step 1: Get Your Extension ID**
1. Go to `chrome://extensions/`
2. Find "Price Comparison Tool"
3. Copy the ID (long string of letters/numbers)

### **Step 2: Update Extension Manifest**
In `chrome-extension/manifest.json`:
```json
{
  "host_permissions": [
    "https://your-production-url.com/*"
  ]
}
```

### **Step 3: Update Extension Code**
In `chrome-extension/popup/popup.js`:
```javascript
const API_BASE_URL = 'https://your-production-url.com';
```

### **Step 4: Update CORS in Backend**
In your deployed backend, update the allowed origins:
```go
allowedOrigins := []string{
    "chrome-extension://YOUR_EXTENSION_ID_HERE",
    "https://yourdomain.com"
}
```

## 🧪 **Testing Your Deployment**

### **1. Test Backend Health**
```bash
curl https://your-production-url.com/health
# Should return: {"status":"healthy"}
```

### **2. Test API Endpoints**
```bash
curl "https://your-production-url.com/api/products/iPhone%2015"
# Should return product data
```

### **3. Test Chrome Extension**
1. **Reload your extension** in Chrome
2. **Test search functionality**
3. **Verify "View Product" links work**

## 🔍 **Monitoring and Maintenance**

### **1. Set Up Logging**
- **Google Cloud**: Use Cloud Logging
- **Heroku**: Use Heroku Logs
- **DigitalOcean**: Use App Platform logs

### **2. Set Up Alerts**
- **Health check failures**
- **High error rates**
- **API response times**

### **3. Regular Maintenance**
- **Monitor API usage** (SERP API limits)
- **Check Redis memory usage**
- **Review access logs**

## 🚨 **Common Issues and Solutions**

### **Issue: CORS Errors**
**Solution**: Update allowed origins in your backend CORS configuration

### **Issue: Redis Connection Failed**
**Solution**: Check Redis credentials and network access

### **Issue: API Key Invalid**
**Solution**: Verify SERP_API_KEY environment variable is set correctly

### **Issue: Extension Can't Connect**
**Solution**: Check host_permissions in manifest.json and CORS settings

## 💰 **Cost Estimation**

### **Google Cloud Run**
- **Low traffic**: $5-20/month
- **Medium traffic**: $20-100/month
- **High traffic**: $100+/month

### **Heroku**
- **Free tier**: $0/month (limited)
- **Basic dyno**: $7/month
- **Standard dyno**: $25/month

### **DigitalOcean**
- **Basic app**: $5/month
- **Pro app**: $12/month

## 🎯 **Next Steps After Deployment**

1. **Test thoroughly** with your Chrome extension
2. **Monitor performance** and error rates
3. **Set up alerts** for critical issues
4. **Consider publishing** to Chrome Web Store
5. **Add analytics** to track usage

## 🆘 **Getting Help**

- **Google Cloud**: [Cloud Run Documentation](https://cloud.google.com/run/docs)
- **Heroku**: [Heroku Dev Center](https://devcenter.heroku.com/)
- **DigitalOcean**: [App Platform Docs](https://docs.digitalocean.com/products/app-platform/)

---

**🎉 Congratulations! You now have a production-ready price comparison API!**
