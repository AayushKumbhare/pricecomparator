// Content script that runs on web pages
console.log('Price Comparison Tool: Content script loaded');

// Listen for messages from the popup or background script
chrome.runtime.onMessage.addListener(function(request, sender, sendResponse) {
    if (request.action === 'getPageInfo') {
        // Extract product information from the current page
        const pageInfo = extractProductInfo();
        sendResponse(pageInfo);
    }
});

// Function to extract product information from the current page
function extractProductInfo() {
    const info = {
        title: document.title,
        url: window.location.href,
        productName: '',
        price: '',
        source: window.location.hostname
    };
    
    // Try to extract product name from various sources
    const title = document.title;
    if (title) {
        // Remove common suffixes like "| Amazon", "- Walmart", etc.
        info.productName = title.replace(/\s*[-|]\s*(Amazon|Walmart|eBay|Target|Best Buy).*$/i, '').trim();
    }
    
    // Try to extract price from the page
    const priceSelectors = [
        '.price',
        '.product-price',
        '[data-price]',
        '.sale-price',
        '.current-price',
        '.price-current'
    ];
    
    for (const selector of priceSelectors) {
        const priceElement = document.querySelector(selector);
        if (priceElement) {
            const priceText = priceElement.textContent.trim();
            const priceMatch = priceText.match(/\$?(\d+(?:\.\d{2})?)/);
            if (priceMatch) {
                info.price = priceMatch[1];
                break;
            }
        }
    }
    
    return info;
}

// Add a floating button to compare prices (optional feature)
function addFloatingButton() {
    // Only add if it doesn't already exist
    if (document.getElementById('price-compare-float')) {
        return;
    }
    
    const button = document.createElement('div');
    button.id = 'price-compare-float';
    button.innerHTML = '💰 Compare Prices';
    button.style.cssText = `
        position: fixed;
        bottom: 20px;
        right: 20px;
        background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        color: white;
        padding: 12px 20px;
        border-radius: 25px;
        cursor: pointer;
        font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
        font-size: 14px;
        font-weight: 600;
        box-shadow: 0 4px 12px rgba(0,0,0,0.2);
        z-index: 10000;
        transition: transform 0.2s ease;
    `;
    
    button.addEventListener('mouseenter', function() {
        this.style.transform = 'scale(1.05)';
    });
    
    button.addEventListener('mouseleave', function() {
        this.style.transform = 'scale(1)';
    });
    
    button.addEventListener('click', function() {
        // Open the extension popup or send message to background script
        chrome.runtime.sendMessage({
            action: 'openPopup',
            productInfo: extractProductInfo()
        });
    });
    
    document.body.appendChild(button);
}

// Initialize the floating button on e-commerce sites
function initFloatingButton() {
    const ecommerceDomains = [
        'amazon.com',
        'walmart.com',
        'ebay.com',
        'target.com',
        'bestbuy.com',
        'newegg.com'
    ];
    
    const currentDomain = window.location.hostname.toLowerCase();
    if (ecommerceDomains.some(domain => currentDomain.includes(domain))) {
        // Wait for page to fully load
        if (document.readyState === 'loading') {
            document.addEventListener('DOMContentLoaded', addFloatingButton);
        } else {
            addFloatingButton();
        }
    }
}

// Initialize when the script loads
initFloatingButton();
