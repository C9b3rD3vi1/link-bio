#!/bin/bash

# LinkBio Deployment Script
# Usage: ./deploy.sh [production]

set -e

APP_NAME="linkbio"
APP_DIR="/var/www/linkbio"
DOMAIN="linkbio.simuxtech.com"
PORT=8080

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}🚀 Deploying LinkBio.ke...${NC}"

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    echo -e "${YELLOW}⚠️  Run as root or with sudo for full deployment${NC}"
fi

# Create app directory
echo -e "${GREEN}📁 Creating app directory...${NC}"
sudo mkdir -p $APP_DIR
sudo mkdir -p $APP_DIR/static/uploads

# Build the application
echo -e "${GREEN}🔨 Building Go application...${NC}"
cd ~/Golang/link-bio
CGO_ENABLED=0 go build -o link-bio .

# Copy files to server
echo -e "${GREEN}📦 Copying files...${NC}"
sudo cp link-bio $APP_DIR/
sudo cp -r templates $APP_DIR/
sudo cp -r static $APP_DIR/

# Copy database
if [ -f ~/Golang/link-bio/linkbio.db ]; then
    sudo cp ~/Golang/link-bio/linkbio.db $APP_DIR/
fi

# Set permissions
echo -e "${GREEN}🔐 Setting permissions...${NC}"
sudo chown -R www-data:www-data $APP_DIR
sudo chmod -R 755 $APP_DIR

# Install systemd service
echo -e "${GREEN}📜 Installing systemd service...${NC}"
sudo cp ~/Golang/link-bio/deploy/linkbio.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable linkbio
sudo systemctl restart linkbio

# Check service status
sleep 2
if sudo systemctl is-active --quiet linkbio; then
    echo -e "${GREEN}✅ LinkBio is running!${NC}"
else
    echo -e "${RED}❌ LinkBio failed to start. Check logs:${NC}"
    sudo journalctl -u linkbio -n 20
fi

# Setup Nginx
echo -e "${GREEN}🌐 Configuring Nginx...${NC}"
sudo cp ~/Golang/link-bio/deploy/nginx.conf /etc/nginx/sites-available/$DOMAIN
sudo ln -sf /etc/nginx/sites-available/$DOMAIN /etc/nginx/sites-enabled/

# Test nginx config
sudo nginx -t && sudo systemctl reload nginx

echo -e "${GREEN}✅ Deployment complete!${NC}"
echo -e "${YELLOW}📝 Next steps:${NC}"
echo "  1. Set PesaPal environment variables in /etc/systemd/system/linkbio.service"
echo "  2. Configure SSL: sudo certbot --nginx -d $DOMAIN"
echo "  3. Point DNS A record to server IP"
echo ""
echo -e "🌐 Visit: https://$DOMAIN"
