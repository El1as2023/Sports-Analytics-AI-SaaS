


# ⚽ Sports Analytics AI SaaS

A full-stack web application delivering AI-driven football match predictions. The system aggregates sports data and utilizes Large Language Models (LLMs) to generate detailed match analytics, calculate confidence scores, and provide betting recommendations.

| ![Home](frontend/public/demo1.png) | ![Detail](frontend/public/demo2.png) |


## ✨ Features

- **Live & Upcoming Matches:** Dynamic grid displaying current and upcoming football fixtures.
- **AI-Powered Analytics:** Automated match predictions using the Groq API (LLM).
- **Confidence Scoring:** Visual indicators showing the AI's confidence level for each generated prediction.
- **Modern UI/UX:** Responsive, glassmorphism-inspired interface built with Tailwind CSS v4.
- **Robust Backend:** High-performance RESTful API built with Go, structured around Clean Architecture principles.

## 🛠️ Tech Stack

**Frontend:**
- Next.js (App Router, Server-Side Rendering)
- React & TypeScript
- Tailwind CSS v4

**Backend:**
- Go (Golang)
- PostgreSQL (Database)
- golang-migrate (Database migrations)
- Groq API (LLM integration)

**Infrastructure:**
- Docker & Docker Compose

## 🧠 Architecture & Technical Decisions

- **Go + Clean Architecture:** The backend strictly follows Clean Architecture principles (separating Handlers, Use Cases, and Repositories). This isolates business logic from frameworks and databases, ensuring the application is highly testable, maintainable, and scalable.
- **Next.js SSR:** Fetching data via Server Components ensures API keys and backend URLs remain secure and are not exposed to the client. It also provides a significant performance and SEO boost.
- **Database as Code:** PostgreSQL schema is managed via migration scripts, ensuring reliable state transitions across different environments.
- **AI Integration Pipeline:** The backend constructs highly specific prompts using team statistics and feeds them to the Groq API, parsing the JSON response into structured formats (Prediction, Confidence Score, Reasoning) for the frontend.

## 📂 Repository Structure

```text
.
├── backend/                # Go API server
│   ├── cmd/api/            # Application entrypoint
│   ├── internal/           # Domain, Repositories, Use Cases, Handlers
│   └── migrations/         # PostgreSQL .sql migration files
├── frontend/               # Next.js application
│   └── src/
│       ├── app/            # Next.js App Router pages
│       ├── components/     # Reusable UI components (MatchCard, etc.)
│       ├── lib/            # Server-side API clients
│       └── types/          # TypeScript interfaces
└── docker-compose.yml      # Local infrastructure setup

⚙️ Getting Started
Prerequisites
Make sure you have the following installed on your machine:

Docker & Docker Compose

Go 1.21+

Node.js 18+

1. Clone the repository
```bash
git clone https://github.com/El1as2023/Sports-Analytics-AI-SaaS.git
cd Sports-Analytics-AI-SaaS
```

2. Environment Variables
   Create a .env file in the root directory and provide the necessary keys:

```env

Database
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=sports_db
DB_PORT=5432

External APIs
GROQ_API_KEY=your_groq_api_key_here
FOOTBALL_API_KEY=your_api_football_key_here
```

3. Start the Infrastructure (Database)
```bash
docker-compose up -d
```

4. Run the Backend (Go)
```bash
cd backend
go run cmd/api/main.go
```
The API will be available at http://localhost:8080

5. Run the Frontend (Next.js)
   Open a new terminal window:
```bash
cd frontend
npm install
npm run dev
```
The web app will be available at http://localhost:3000