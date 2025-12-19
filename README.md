# AY.com - Social Media Platform

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)
![Python](https://img.shields.io/badge/Python-3.9+-3776AB?logo=python)
![Svelte](https://img.shields.io/badge/Svelte-5.x-FF3E00?logo=svelte)

AY.com is a modern social media platform inspired by X (Twitter), built with microservices architecture using cutting-edge technologies.

## 📋 Table of Contents

- [Key Features](#-key-features)
- [Technologies](#-technologies)
- [Microservices](#-microservices)
- [Prerequisites](#-prerequisites)
- [Installation & Setup](#-installation--setup)
- [Running the Application](#-running-the-application)
- [API Documentation](#-api-documentation)
- [Project Structure](#-project-structure)
- [Contributing](#-contributing)

## ✨ Key Features

- 🔐 **Authentication & Authorization** - Register, login, JWT token management
- 👥 **Community Management** - Create and manage communities like subreddit/forum
- 💬 **Real-time Chat** - Instant communication using WebSocket
- 📝 **Thread & Posts** - Create, edit, and share posts with comments
- 🏷️ **Category System** - Content organization by categories
- 🤖 **AI Content Moderation** - Harmful message detection using ML
- 🔖 **Bookmark** - Save favorite posts
- 👤 **User Profiles** - Complete user profile management
- 🌙 **Dark/Light Theme** - Customizable theme

## 🛠 Technologies

### Backend

- **Go** - Core microservices
- **gRPC** - Inter-service communication
- **Python/Flask** - AI Service for content moderation
- **PostgreSQL** - Primary database
- **Redis** - Caching & real-time features
- **Docker** - Containerization
- **Protocol Buffers** - Data serialization

### Frontend

- **Svelte 5** - Modern reactive framework
- **TypeScript** - Type-safe JavaScript
- **Vite** - Fast build tool
- **Axios** - HTTP client
- **Svelte SPA Router** - Client-side routing

### AI/ML

- **scikit-learn** - Machine learning
- **TF-IDF** - Text vectorization
- **Sentiment Analysis** - Content classification

## 🔌 Microservices

1. **Auth Service** (Port: 50051)

   - User registration & authentication
   - JWT token generation & validation
   - Email verification
   - Password recovery

2. **Community Service** (Port: 50055)

   - Community CRUD operations
   - Member management
   - Community discovery

3. **Chat Service** (Port: 50052)

   - Real-time messaging
   - Chat rooms
   - Message history

4. **Thread Service** (Port: 50054)

   - Post creation & management
   - Comments & replies
   - Vote system

5. **Category Service** (Port: 50053)

   - Category management
   - Content organization

6. **AI Service** (Port: 5001)

   - Harmful content detection
   - Sentiment analysis
   - Content moderation

7. **API Gateway** (Port: 8080)
   - Request routing
   - Authentication middleware
   - WebSocket connections
   - Swagger documentation

## 📦 Prerequisites

Make sure you have installed:

- **Docker** (v20.10+) & **Docker Compose** (v2.0+)
- **Go** (v1.21+) - if you want development without Docker
- **Node.js** (v18+) & **npm** - for frontend development
- **Python** (v3.9+) - for AI service development

## 🚀 Installation & Setup

### 1. Clone Repository

```bash
git clone https://github.com/yourusername/AY.com.git
cd AY.com
```

### 2. Setup Environment Variables

#### Backend Services

Create `.env` file in `backend/` folder:

```env
# Database
POSTGRES_USER=ay_user
POSTGRES_PASSWORD=ay_password
POSTGRES_DB=ay_auth_db

# JWT
JWT_SECRET=your-super-secret-jwt-key

# Services
AUTH_SERVICE_URL=auth-service:50051
CATEGORY_SERVICE_URL=category-service:50053
CHAT_SERVICE_URL=chat-service:50052
THREAD_SERVICE_URL=thread-service:50054
COMMUNITY_SERVICE_URL=community-service:50055
AI_SERVICE_URL=http://ai-service:5000
```

#### Frontend

Create `.env` file in `frontend/` folder:

```env
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
```

### 3. Setup AI Model

```bash
cd backend/ai-service
# Model is already available in model/ folder
# If you need to retrain, run the notebook:
jupyter notebook AYSentimentAnalysis.ipynb
```

## 🏃 Running the Application

### Using Docker Compose (Recommended)

#### Backend Services

```bash
cd backend
docker-compose up -d
```

Services will run on:

- PostgreSQL: `localhost:5432`
- PgAdmin: `http://localhost:5050`
- API Gateway: `http://localhost:8080`
- Auth Service: `localhost:50051`
- Community Service: `localhost:50055`
- Chat Service: `localhost:50052`
- Thread Service: `localhost:50054`
- Category Service: `localhost:50053`
- AI Service: `http://localhost:5001`

#### Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend will run on: `http://localhost:5173`

### Development Mode (Without Docker)

#### Backend Services

1. **Start PostgreSQL**

```bash
docker run -d \
  --name postgres \
  -e POSTGRES_USER=ay_user \
  -e POSTGRES_PASSWORD=ay_password \
  -e POSTGRES_DB=ay_auth_db \
  -p 5432:5432 \
  postgres:15
```

2. **Run Services**

```bash
# Auth Service
cd backend/auth-service
go run main.go

# Category Service
cd backend/category-service
go run main.go handler.go

# Community Service
cd backend/community-service
go run main.go

# Thread Service
cd backend/thread-service
go run main.go

# Chat Service
cd backend/chat-service
go run main.go

# AI Service
cd backend/ai-service
pip install -r requirements.txt
python app/main.py

# API Gateway
cd backend/api-gateway
go run main.go models.go
```

## 📚 API Documentation

After running API Gateway, access Swagger documentation at:

```
http://localhost:8080/swagger/index.html
```

### Main Endpoints

#### Authentication

- `POST /register` - Register new user
- `POST /login` - Login user
- `POST /logout` - Logout user
- `GET /profile` - Get user profile

#### Communities

- `GET /communities` - List all communities
- `POST /communities` - Create new community
- `GET /communities/{id}` - Get community detail
- `PUT /communities/{id}` - Update community
- `DELETE /communities/{id}` - Delete community

#### Threads

- `GET /threads` - List threads
- `POST /threads` - Create new thread
- `GET /threads/{id}` - Get thread detail
- `POST /threads/{id}/comments` - Add comment

#### Chat

- `GET /chats` - List chat rooms
- `POST /chats` - Create chat room
- `WS /ws/chat` - WebSocket connection

#### AI Moderation

- `POST /ai/predict` - Check harmful content

## 📁 Project Structure

```
AY.com/
├── backend/
│   ├── docker-compose.yml
│   ├── auth-service/          # Authentication & user management
│   ├── category-service/      # Category management
│   ├── chat-service/          # Real-time chat
│   ├── community-service/     # Community features
│   ├── thread-service/        # Posts & threads
│   ├── ai-service/            # AI content moderation
│   └── api-gateway/           # API Gateway & routing
├── frontend/
│   ├── src/
│   │   ├── components/        # Svelte components
│   │   ├── pages/            # Page components
│   │   ├── libs/             # Utilities & helpers
│   │   ├── store/            # State management
│   │   └── types/            # TypeScript types
│   ├── public/               # Static assets
│   └── package.json
└── README.md
```

## 🧪 Testing

### Backend

```bash
cd backend/[service-name]
go test ./...
```

### Frontend

```bash
cd frontend
npm run check
npm run lint
```

## 🔨 Production Build

### Backend

```bash
cd backend
docker-compose -f docker-compose.prod.yml up -d --build
```

### Frontend

```bash
cd frontend
npm run build
# Output will be in the dist/ folder
```

## 🤝 Contributing

Contributions are welcome! Please:

1. Fork this repository
2. Create a feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Create a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👥 Team

Developed with ❤️ by WEB-ED-242 Team

## 📞 Contact & Support

- Email: support@ay.com
- Website: https://ay.com

---

**Happy Coding! 🚀**
"# AY.com"
