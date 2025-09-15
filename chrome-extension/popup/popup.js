// Chrome Extension Popup JavaScript
document.addEventListener('DOMContentLoaded', function() {
    const searchBtn = document.getElementById('searchBtn');
    const productInput = document.getElementById('productInput');
    const resultsDiv = document.getElementById('results');
    const loadingDiv = document.getElementById('loading');
    const validUrlsOnlyToggle = document.getElementById('validUrlsOnly');
    const filterInfo = document.getElementById('filterInfo');
    
    // API base URL (your Go backend)
    const API_BASE_URL = 'http://localhost:8080';
    
    // Store the last search results for filtering
    let lastSearchResults = null;
    let lastSearchTerm = '';
    
    // Search button click handler
    searchBtn.addEventListener('click', function() {
        const productName = productInput.value.trim();
        if (!productName) {
            showError('Please enter a product name');
            return;
        }
        
        searchProducts(productName);
    });
    
    // Enter key handler for input field
    productInput.addEventListener('keypress', function(e) {
        if (e.key === 'Enter') {
            const productName = productInput.value.trim();
            if (productName) {
                searchProducts(productName);
            }
        }
    });
    
    // Toggle change handler
    validUrlsOnlyToggle.addEventListener('change', function() {
        if (lastSearchResults) {
            displayResults(lastSearchResults, lastSearchTerm);
        }
    });
    
    // Main search function
    async function searchProducts(productName) {
        try {
            // Show loading state
            showLoading(true);
            clearResults();
            
            const apiUrl = `${API_BASE_URL}/api/products/${encodeURIComponent(productName)}`;
            
            // Make API call to your Go backend
            const response = await fetch(apiUrl);
            
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            
            const data = await response.json();
            
            // Store results for filtering
            lastSearchResults = data.Products;
            lastSearchTerm = productName;
            
            // Hide loading and show results
            showLoading(false);
            displayResults(data.Products, productName);
            
        } catch (error) {
            showLoading(false);
            showError(`Search failed: ${error.message}`);
        }
    }
    
    // Display search results
    function displayResults(products, searchTerm) {
        if (!products || products.length === 0) {
            resultsDiv.innerHTML = `
                <div class="no-results">
                    <p>No products found for "${searchTerm}"</p>
                    <p>Try a different search term</p>
                </div>
            `;
            return;
        }
        
        // Apply filtering based on toggle
        const showOnlyValidUrls = validUrlsOnlyToggle.checked;
        let filteredProducts = products;
        let filterMessage = '';
        
        if (showOnlyValidUrls) {
            filteredProducts = products.filter(p => p.URL && p.URL.trim() !== '' && p.URL !== '#');
            filterMessage = `Filtered: ${filteredProducts.length} of ${products.length} products have valid links`;
        } else {
            filterMessage = `Showing all ${products.length} products`;
        }
        
        // Update filter info
        filterInfo.textContent = filterMessage;
        
        if (filteredProducts.length === 0) {
            resultsDiv.innerHTML = `
                <div class="no-results">
                    <p>No products with valid links found for "${searchTerm}"</p>
                    <p>Try unchecking "Show only products with valid links" to see all results</p>
                </div>
            `;
            return;
        }
        
        // Show first 10 products to avoid overwhelming the popup
        const maxDisplay = Math.min(filteredProducts.length, 10);
        const productsToShow = filteredProducts.slice(0, maxDisplay);
        
        let html = `<h3>Found ${filteredProducts.length} products for "${searchTerm}"</h3>`;
        
        // Count products with valid URLs
        const productsWithUrls = products.filter(p => p.URL && p.URL.trim() !== '' && p.URL !== '#').length;
        html += `<p class="url-info">📊 ${productsWithUrls} of ${products.length} products have valid links</p>`;
        
        productsToShow.forEach((product, index) => {
            const price = product.Price > 0 ? `$${product.Price.toFixed(2)}` : 'Price not available';
            const source = product.Engine || 'Unknown source';
            const url = product.URL && product.URL.trim() !== '' && product.URL !== '#' ? product.URL : null;
            
            html += `
                <div class="product-item">
                    <h3>${product.Name || 'No name'}</h3>
                    <p class="price">${price}</p>
                    <p class="source">${source}</p>
                    ${url ? 
                        `<a href="${url}" target="_blank" rel="noopener noreferrer" class="valid-link">
                            🔗 View Product
                        </a>` : 
                        `<span class="no-url">❌ No URL Available</span>`
                    }
                </div>
            `;
        });
        
        if (filteredProducts.length > maxDisplay) {
            html += `<p class="no-results">... and ${filteredProducts.length - maxDisplay} more products</p>`;
        }
        
        // Add URL quality information
        if (productsWithUrls < products.length) {
            html += `
                <div class="url-quality-info">
                    <h4>💡 URL Quality Information:</h4>
                    <p><strong>Google Shopping:</strong> Often has empty URLs due to API limitations</p>
                    <p><strong>Walmart:</strong> Usually has valid product URLs</p>
                    <p><strong>eBay:</strong> Should have valid auction URLs</p>
                    <p><em>Products without URLs cannot be clicked to view the actual product page.</em></p>
                </div>
            `;
        }
        
        resultsDiv.innerHTML = html;
    }
    
    // Show loading state
    function showLoading(show) {
        if (show) {
            loadingDiv.classList.remove('hidden');
        } else {
            loadingDiv.classList.add('hidden');
        }
    }
    
    // Show error message
    function showError(message) {
        resultsDiv.innerHTML = `<div class="error">❌ ${message}</div>`;
    }
    
    // Clear results
    function clearResults() {
        resultsDiv.innerHTML = '';
    }
    
    // Focus on input when popup opens
    productInput.focus();
    
    // Add some helpful tips
    setTimeout(() => {
        if (resultsDiv.innerHTML === '') {
            resultsDiv.innerHTML = `
                <div class="no-results">
                    <p>💡 <strong>How to use:</strong></p>
                    <p>1. Enter a product name above</p>
                    <p>2. Click Search or press Enter</p>
                    <p>3. Compare prices across stores</p>
                    <p>4. Click "View Product" to visit</p>
                    <hr>
                    <p><strong>💡 Pro Tip:</strong></p>
                    <p>Use the toggle below to show only products with clickable links!</p>
                </div>
            `;
        }
    }, 500);
});
