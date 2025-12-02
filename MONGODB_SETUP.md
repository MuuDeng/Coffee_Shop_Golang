# MongoDB Setup Guide

This guide will help you set up MongoDB for the Coffee Shop Data Structures application.

## Options for MongoDB

### Option 1: MongoDB Atlas (Cloud Database) ✅ **Pre-configured**

Your MongoDB Atlas connection is already configured in the backend:
```
mongodb+srv://root:nuERWHczXOStG7HV@muudeng.wwgnh1z.mongodb.net/?appName=MuuDeng
```

**Current Status**: ⚠️ Connection failing due to network/TLS issues

**Troubleshooting Steps**:
1. Check if you have internet connectivity
2. Verify firewall settings allow MongoDB Atlas connections
3. Try accessing your MongoDB Atlas dashboard to confirm cluster is active
4. Check if your IP is whitelisted in MongoDB Atlas

### Option 2: Local MongoDB Installation

#### For Windows:
1. Download MongoDB Community Server from [mongodb.com](https://www.mongodb.com/try/download/community)
2. Run the installer with default settings
3. Start MongoDB service:
   ```bash
   # Option A: Start as service
   net start MongoDB

   # Option B: Start manually
   "C:\Program Files\MongoDB\Server\6.0\bin\mongod.exe"
   ```

#### For macOS:
```bash
# Using Homebrew
brew tap mongodb/brew
brew install mongodb-community
brew services start mongodb-community

# Or manually
mongod --config /usr/local/etc/mongod.conf
```

#### For Linux:
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install -y mongodb
sudo systemctl start mongod
sudo systemctl enable mongod

# Or using snap
sudo snap install mongodb
sudo systemctl start snap.mongodb.mongod.service
```

### Option 3: MongoDB Docker

```bash
# Pull and run MongoDB container
docker run --name coffee-shop-mongo -p 27017:27017 -d mongo:latest

# Or with volume persistence
docker run --name coffee-shop-mongo -p 27017:27017 -v mongo-data:/data/db -d mongo:latest
```

## Verifying MongoDB Connection

Once MongoDB is running, test the connection:

```bash
# Test with mongosh (MongoDB Shell)
mongosh "mongodb://localhost:27017"

# Test with traditional mongo shell
mongo "mongodb://localhost:27017"

# Or test with telnet
telnet localhost 27017
```

## Database Structure

The application uses the following database structure:

- **Database**: `coffee_shop`
- **Collections**:
  - `orders` - Store order documents
  - `menu` - Store menu items
  - `order_history` - Store completed orders

## Current Application Status

The application is currently running in **in-memory mode** because MongoDB connections failed. This means:

✅ **Works**: All data structures (Queue, Stack, Tree) function correctly
✅ **Works**: API endpoints respond properly
✅ **Works**: Frontend can interact with the application
⚠️ **Limited**: Data is not persisted and will be lost on restart

## What to Do Next

1. **Choose a MongoDB setup option** (Atlas, Local, or Docker)
2. **Start MongoDB service**
3. **Restart the backend** to test the connection:
   ```bash
   # Stop the current backend (Ctrl+C)
   # Restart it
   cd backend
   go run main.go
   ```

The application will automatically try to connect to MongoDB Atlas first, then fall back to local MongoDB if needed.

## Troubleshooting Common Issues

### "Connection refused" error
- MongoDB is not running
- Wrong port (default is 27017)
- Firewall blocking the connection

### "TLS/internal error" (Atlas)
- Network connectivity issues
- Firewall blocking outbound connections
- MongoDB Atlas cluster not accessible from your location

### "Authentication failed"
- Wrong username/password
- User doesn't have proper permissions
- IP not whitelisted (for Atlas)

## Need Help?

If you encounter issues:
1. Check MongoDB logs
2. Verify network connectivity
3. Try connecting with MongoDB Compass or mongosh
4. Check the application logs for specific error messages