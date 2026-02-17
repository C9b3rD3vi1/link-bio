# LinkBio.ke Deployment Guide

## Quick Deploy

```bash
# 1. Upload files to server
scp -r ~/Golang/link-bio/* user@server:/var/www/linkbio/

# 2. Copy service file
sudo cp deploy/linkbio.service /etc/systemd/system/

# 3. Copy nginx config
sudo cp deploy/nginx.conf /etc/nginx/sites-available/linkbio.simuxtech.com
sudo ln -s /etc/nginx/sites-available/linkbio.simuxtech.com /etc/nginx/sites-enabled/

# 4. Start service
sudo systemctl daemon-reload
sudo systemctl enable linkbio
sudo systemctl start linkbio

# 5. Get SSL (after DNS points to server)
sudo certbot --nginx -d linkbio.simuxtech.com
```

## Environment Variables

Edit `/etc/systemd/system/linkbio.service`:

```
PesaPalConsumerKey=your_consumer_key
PesaPalConsumerSecret=your_consumer_secret
PesaPalEnvironment=live
PesaPalCallbackURL=https://linkbio.simuxtech.com/pesapal/callback
```

Then: `sudo systemctl restart linkbio`

## Files

| File | Description |
|------|-------------|
| `linkbio.service` | Systemd service |
| `nginx.conf` | Nginx config with SSL |
| `deploy.sh` | Auto-deploy script |
