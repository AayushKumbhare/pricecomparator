// Background service worker for the Chrome extension
console.log('Price Comparison Tool: Background script loaded');

// Handle extension installation
chrome.runtime.onInstalled.addListener(function(details) {
    if (details.reason === 'install') {
        console.log('Extension installed for the first time');
        
        // Set default settings
        chrome.storage.local.set({
            'apiBaseUrl': 'http://localhost:8080',
            'showFloatingButton': true,
            'maxResults': 10
        });
        
        // Open welcome page (optional)
        chrome.tabs.create({
            url: chrome.runtime.getURL('welcome.html')
        });
    }
});

// Listen for messages from content scripts and popup
chrome.runtime.onMessage.addListener(function(request, sender, sendResponse) {
    console.log('Background received message:', request);
    
    if (request.action === 'openPopup') {
        // Handle opening popup from content script
        chrome.action.openPopup();
        sendResponse({success: true});
    }
    
    if (request.action === 'getSettings') {
        // Return current settings
        chrome.storage.local.get(['apiBaseUrl', 'showFloatingButton', 'maxResults'], function(result) {
            sendResponse(result);
        });
        return true; // Keep message channel open for async response
    }
    
    if (request.action === 'updateSettings') {
        // Update settings
        chrome.storage.local.set(request.settings, function() {
            sendResponse({success: true});
        });
        return true;
    }
    
    if (request.action === 'testConnection') {
        // Test connection to the Go backend
        testBackendConnection(request.apiUrl).then(function(result) {
            sendResponse(result);
        });
        return true;
    }
});

// Test connection to the Go backend
async function testBackendConnection(apiUrl) {
    try {
        const response = await fetch(`${apiUrl}/health`);
        if (response.ok) {
            return {success: true, message: 'Connection successful'};
        } else {
            return {success: false, message: `HTTP ${response.status}: ${response.statusText}`};
        }
    } catch (error) {
        return {success: false, message: `Connection failed: ${error.message}`};
    }
}

// Handle extension icon click
chrome.action.onClicked.addListener(function(tab) {
    // This will open the popup automatically due to manifest configuration
    console.log('Extension icon clicked on tab:', tab.id);
});

// Optional: Add context menu item
chrome.runtime.onInstalled.addListener(function() {
    chrome.contextMenus.create({
        id: 'comparePrices',
        title: 'Compare Prices',
        contexts: ['selection', 'link']
    });
});

chrome.contextMenus.onClicked.addListener(function(info, tab) {
    if (info.menuItemId === 'comparePrices') {
        if (info.selectionText) {
            // User selected text - search for that product
            chrome.tabs.sendMessage(tab.id, {
                action: 'searchProduct',
                productName: info.selectionText
            });
        } else if (info.linkUrl) {
            // User right-clicked on a link
            chrome.tabs.sendMessage(tab.id, {
                action: 'analyzeLink',
                url: info.linkUrl
            });
        }
    }
});

// Handle tab updates to inject content script when needed
chrome.tabs.onUpdated.addListener(function(tabId, changeInfo, tab) {
    if (changeInfo.status === 'complete' && tab.url) {
        // Check if this is an e-commerce site
        const ecommerceDomains = [
            'amazon.com',
            'walmart.com',
            'ebay.com',
            'target.com',
            'bestbuy.com',
            'newegg.com'
        ];
        
        const isEcommerce = ecommerceDomains.some(domain => 
            tab.url.toLowerCase().includes(domain)
        );
        
        if (isEcommerce) {
            // Inject content script if not already injected
            chrome.scripting.executeScript({
                target: {tabId: tabId},
                files: ['content/content.js']
            }).catch(function(error) {
                // Script might already be injected, ignore error
                console.log('Content script injection result:', error);
            });
        }
    }
});
