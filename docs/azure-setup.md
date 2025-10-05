# Azure Setup Guide - File Vault Application

## Prerequisites
- Microsoft account
- GitHub repository with your application code
- Basic understanding of Azure services

## Part 1: Azure Account Setup

### Step 1: Create Azure Account
1. Go to https://azure.microsoft.com/
2. Click "Start free" button
3. Sign up with your Microsoft account (or create one)
4. You'll get $200 free credits for 30 days
5. Enter payment details (won't be charged during free trial)
6. Verify your phone number

### Step 2: Access Azure Portal
1. Go to https://portal.azure.com/
2. Sign in with your Microsoft account
3. You'll see the Azure Dashboard

## Part 2: Create Azure Resources

### Step 1: Create Resource Group
1. In Azure Portal, click "Create a resource" (+ icon)
2. Search for "Resource group"
3. Click Create
4. Fill in:
   - **Subscription:** Select your subscription
   - **Resource group:** `filevault-rg`
   - **Region:** Choose nearest (e.g., East US)
5. Click Review + create → Create

### Step 2: Create PostgreSQL Database
1. Click "Create a resource"
2. Search for "Azure Database for PostgreSQL"
3. Select "Flexible server"
4. Click Create
5. Configure:

**Basics Tab:**
- Resource group: `filevault-rg`
- Server name: `filevault-db-server`
- Region: Same as resource group
- PostgreSQL version: 15
- Workload type: Development
- Compute + storage: Click Configure server
  - Select Burstable → B1ms (cheapest option)
  - Storage: 32 GiB
  - Click Save
- Admin username: `filevaultadmin`
- Password: `YourSecurePassword123!`

**Networking Tab:**
- Connectivity method: Public access
- Allow public access: Check this
- Firewall rules:
  - Add rule: AllowAll → Start IP: 0.0.0.0 → End IP: 255.255.255.255
  - Add current client IP (click the link)

6. Click Review + create → Create (takes ~5-10 minutes)

### Step 3: Create App Service Plan
1. Click "Create a resource"
2. Search for "App Service Plan"
3. Click Create
4. Configure:
   - Resource group: `filevault-rg`
   - Name: `filevault-plan`
   - Operating System: Linux
   - Region: Same as before
   - Pricing Tier: Click Change size
     - Select Dev/Test tab
     - Choose F1 (Free) or B1 (Basic)
5. Click Review + create → Create

### Step 4: Create Web App for Backend
1. Click "Create a resource"
2. Search for "Web App"
3. Click Create
4. Configure:

**Basics Tab:**
- Resource group: `filevault-rg`
- Name: `filevault-backend` (must be unique globally)
- Publish: Docker Container
- Operating System: Linux
- Region: Same as before
- App Service Plan: `filevault-plan`

**Docker Tab:**
- Options: Single Container
- Image Source: Docker Hub
- Access Type: Public
- Image and tag: `golang:1.21-alpine` (temporary, will update later)

5. Click Review + create → Create

### Step 5: Create Web App for Frontend
Repeat Step 4 but with:
- Name: `filevault-frontend`
- Image and tag: `node:18-alpine` (temporary)

### Step 6: Create Storage Account
1. Click "Create a resource"
2. Search for "Storage account"
3. Click Create
4. Configure:
   - Resource group: `filevault-rg`
   - Storage account name: `filevalultstorage` (must be unique, lowercase only)
   - Region: Same as before
   - Performance: Standard
   - Redundancy: LRS (Locally-redundant storage)
5. Click Review + create → Create
6. After creation, go to the storage account
7. Navigate to Containers → + Container
   - Name: `uploads`
   - Public access level: Private

### Step 7: Create Container Registry
1. Click "Create a resource"
2. Search for "Container Registry"
3. Click Create
4. Configure:
   - Resource group: `filevault-rg`
   - Registry name: `filevaultregistry` (must be unique)
   - Location: Same as before
   - SKU: Basic
5. Click Review + create → Create
6. After creation, go to the registry
7. Navigate to Access keys in left menu
8. Enable Admin user
9. Note down:
   - Login server: `filevaultregistry.azurecr.io`
   - Username: `filevaultregistry`
   - Password: (copy one of them)

## Part 3: Configure GitHub Repository

### Step 1: Prepare Your Repository
1. Go to your GitHub repository
2. Make sure all code is committed and pushed

### Step 2: Add GitHub Secrets
1. In your repository, go to Settings → Secrets and variables → Actions
2. Click New repository secret
3. Add these secrets one by one:
   - `AZURE_REGISTRY_URL`: `filevaultregistry.azurecr.io`
   - `AZURE_REGISTRY_USERNAME`: `filevaultregistry`
   - `AZURE_REGISTRY_PASSWORD`: (password from container registry)
   - `AZURE_BACKEND_APP_NAME`: `filevault-backend`
   - `AZURE_FRONTEND_APP_NAME`: `filevault-frontend`
   - `AZURE_WEBAPP_PUBLISH_PROFILE_BACKEND`: (we'll get this)
   - `AZURE_WEBAPP_PUBLISH_PROFILE_FRONTEND`: (we'll get this)
   - `DB_HOST`: `filevault-db-server.postgres.database.azure.com`
   - `DB_USER`: `filevaultadmin`
   - `DB_PASSWORD`: `YourSecurePassword123!`
   - `DB_NAME`: `filevault_db`
   - `STORAGE_CONNECTION_STRING`: (we'll get this)
   - `JWT_SECRET`: `your-super-secret-jwt-key-change-in-production`

### Step 3: Get Publish Profiles
1. Go to Azure Portal
2. Navigate to your backend web app (`filevault-backend`)
3. Click Get publish profile in the top bar
4. Open the downloaded file in notepad
5. Copy entire content
6. Add as GitHub secret: `AZURE_WEBAPP_PUBLISH_PROFILE_BACKEND`
7. Repeat for frontend app → `AZURE_WEBAPP_PUBLISH_PROFILE_FRONTEND`

### Step 4: Get Storage Connection String
1. Go to your Storage Account in Azure Portal
2. Navigate to Access keys in left menu
3. Click Show next to Connection string
4. Copy the connection string
5. Add as GitHub secret: `STORAGE_CONNECTION_STRING`

## Part 4: Configure Azure Web Apps

### Step 1: Configure Backend App
1. Go to your backend web app in Azure Portal
2. Navigate to Configuration in left menu
3. Click New application setting and add:
   - `PORT`: `8080`
   - `DATABASE_URL`: `postgresql://filevaultadmin@filevault-db-server:YourSecurePassword123!@filevault-db-server.postgres.database.azure.com:5432/filevault_db?sslmode=require`
   - `JWT_SECRET`: `your-super-secret-jwt-key`
   - `STORAGE_PATH`: `/tmp/storage`
   - `MAX_FILE_SIZE`: `10485760`
   - `RATE_LIMIT`: `2`
   - `STORAGE_QUOTA`: `104857600`
   - `CORS_ALLOWED_ORIGINS`: `https://filevault-frontend.azurewebsites.net`
4. Click Save → Continue

### Step 2: Configure Frontend App
1. Go to your frontend web app
2. Navigate to Configuration
3. Add application settings:
   - `VITE_API_URL`: `https://filevault-backend.azurewebsites.net/api/v1`
   - `VITE_MAX_FILE_SIZE`: `10485760`
4. Click Save → Continue

### Step 3: Configure Container Settings
1. For backend app, go to Deployment Center
2. Settings:
   - Registry: Azure Container Registry
   - Registry: Select your registry
   - Image: `filevault-backend`
   - Tag: `latest`
   - Continuous deployment: On
3. Click Save
4. Repeat for frontend app with `filevault-frontend` image

## Part 5: Database Setup

### Step 1: Create Database
1. Go to your PostgreSQL server in Azure Portal
2. Navigate to Databases in left menu
3. Click Add → Name: `filevault_db`

### Step 2: Run Migrations (Manual Method)
1. In Azure Portal, go to your PostgreSQL server
2. Navigate to Query editor (preview)
3. Login with your admin credentials
4. Copy all SQL from your migration files
5. Paste and execute in query editor

## Part 6: Deploy and Test

### Step 1: Trigger Deployment
1. Go to your GitHub repository
2. Make a small change (like updating README)
3. Commit and push to main branch
4. Go to Actions tab to watch the pipeline

### Step 2: Monitor Deployment
- Pipeline should take ~10-15 minutes
- Check each step for errors
- If successful, all steps will show green checkmarks

### Step 3: Access Your Application
- Frontend URL: https://filevault-frontend.azurewebsites.net
- Backend URL: https://filevault-backend.azurewebsites.net
- Test the application by registering a new user

## Part 7: Troubleshooting

### Common Issues and Solutions

**Container crashes on startup:**
- Check Log stream in Azure Portal
- Verify environment variables
- Check database connection

**Database connection fails:**
- Ensure firewall rules allow Azure services
- Check connection string format
- Verify SSL mode is set

**CORS errors:**
- Update CORS settings in backend configuration
- Ensure frontend URL is whitelisted

**Storage issues:**
- Verify storage connection string
- Check container permissions
- Ensure SAS tokens are valid

### View Logs
- Go to your web app in Azure Portal
- Navigate to Log stream for real-time logs
- Or go to Logs for querying historical logs

## Part 8: Cost Optimization

### Free/Cheap Options
- **App Service:** Use F1 (Free) tier initially
- **Database:** Use Basic tier with minimal storage
- **Storage:** Use LRS redundancy
- **Container Registry:** Basic tier

### Monitoring Costs
- Go to Cost Management + Billing in Azure Portal
- Set up budget alerts
- Review cost analysis regularly

## Part 9: Custom Domain (Optional)
1. Purchase domain from any registrar
2. In Azure Portal, go to your frontend app
3. Navigate to Custom domains
4. Click Add custom domain
5. Follow verification steps
6. Update DNS records at your registrar
7. Enable HTTPS with free Azure certificate
