#!/usr/bin/env python3
"""
Simple icon generator for Chrome extension
This creates basic placeholder icons - you should replace these with proper designs
"""

try:
    from PIL import Image, ImageDraw, ImageFont
    import os
except ImportError:
    print("❌ PIL (Pillow) not installed. Install with: pip install Pillow")
    print("Or manually create PNG icons in the chrome-extension/icons/ folder")
    exit(1)

def create_icon(size, filename):
    """Create a simple icon with the specified size"""
    # Create a new image with a gradient background
    img = Image.new('RGBA', (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    
    # Create gradient background
    for y in range(size):
        # Blue to purple gradient
        r = int(102 + (y / size) * 52)  # 102 to 154
        g = int(126 + (y / size) * 26)  # 126 to 152
        b = int(234 + (y / size) * 28)  # 234 to 162
        draw.line([(0, y), (size, y)], fill=(r, g, b, 255))
    
    # Add a simple dollar sign symbol
    try:
        # Try to use a system font
        font_size = size // 3
        font = ImageFont.truetype("/System/Library/Fonts/Arial.ttf", font_size)
    except:
        # Fallback to default font
        font = ImageFont.load_default()
    
    # Draw dollar sign
    text = "$"
    text_bbox = draw.textbbox((0, 0), text, font=font)
    text_width = text_bbox[2] - text_bbox[0]
    text_height = text_bbox[3] - text_bbox[1]
    
    x = (size - text_width) // 2
    y = (size - text_height) // 2
    
    # Add white outline
    for dx in [-1, 0, 1]:
        for dy in [-1, 0, 1]:
            if dx != 0 or dy != 0:
                draw.text((x + dx, y + dy), text, fill=(255, 255, 255, 255), font=font)
    
    # Draw main text
    draw.text((x, y), text, fill=(255, 255, 255, 255), font=font)
    
    # Save the icon
    img.save(filename, 'PNG')
    print(f"✅ Created {filename} ({size}x{size})")

def main():
    """Generate all required icons"""
    print("🎨 Generating Chrome Extension Icons")
    print("===================================")
    
    # Ensure icons directory exists
    icons_dir = "chrome-extension/icons"
    os.makedirs(icons_dir, exist_ok=True)
    
    # Generate icons for different sizes
    icon_sizes = [16, 48, 128]
    
    for size in icon_sizes:
        filename = f"{icons_dir}/icon{size}.png"
        create_icon(size, filename)
    
    print("\n🎉 All icons created successfully!")
    print("💡 These are placeholder icons - consider creating custom designs")
    print("📁 Icons saved in: chrome-extension/icons/")
    print("\n🚀 Next steps:")
    print("1. Start your Go backend: go run main.go")
    print("2. Install the Chrome extension from chrome-extension/ folder")
    print("3. Start comparing prices! 💰")

if __name__ == "__main__":
    main()
