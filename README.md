# 💬 Chat Anonim - Real-time WebSocket Chat

Aplikasi chat real-time menggunakan WebSocket dengan Go backend dan HTML frontend.

## ✨ Fitur

- 💬 Chat real-time dengan WebSocket
- 🏠 10 room chat yang berbeda
- 📱 Responsive design untuk mobile dan desktop
- 🔄 Auto-reconnect saat koneksi terputus
- 🎨 UI/UX yang modern dan menarik
- ⚡ Performa tinggi dengan Go

## 🚀 Cara Menjalankan

### Lokal Development

1. **Install Go** (versi 1.21 atau lebih baru)
2. **Clone repository**
   ```bash
   git clone <repository-url>
   cd belajar
   ```

3. **Install dependencies**
   ```bash
   go mod tidy
   ```

4. **Jalankan aplikasi**
   ```bash
   go run main.go
   ```

5. **Buka browser** dan akses `http://localhost:8080`

### Docker Deployment

1. **Build Docker image**
   ```bash
   docker build -t chat-app .
   ```

2. **Jalankan container**
   ```bash
   docker run -p 8080:8080 chat-app
   ```

### Deployment ke Cloud

#### Heroku
1. Install Heroku CLI
2. Login ke Heroku
3. Buat app baru: `heroku create your-app-name`
4. Deploy: `git push heroku main`

#### Railway
1. Connect repository ke Railway
2. Set environment variable `PORT` (otomatis)
3. Deploy otomatis

#### DigitalOcean App Platform
1. Connect repository
2. Set build command: `go build -o main .`
3. Set run command: `./main`
4. Set port: `8080`

#### Google Cloud Run
```bash
# Build dan push ke Container Registry
docker build -t gcr.io/PROJECT-ID/chat-app .
docker push gcr.io/PROJECT-ID/chat-app

# Deploy ke Cloud Run
gcloud run deploy chat-app --image gcr.io/PROJECT-ID/chat-app --platform managed
```

## 📁 Struktur Project

```
belajar/
├── main.go          # Go server dengan WebSocket
├── index.html       # Frontend HTML/CSS/JS
├── go.mod           # Go module dependencies
├── Dockerfile       # Docker configuration
├── .dockerignore    # Docker ignore file
└── README.md        # Documentation
```

## 🔧 Konfigurasi

### Environment Variables

- `PORT`: Port server (default: 8080)

### Room Configuration

Aplikasi memiliki 10 room chat:
- Room 1 - Room 10
- Maksimal 10 user per room
- Real-time messaging

## 🛠️ Tech Stack

- **Backend**: Go 1.21
- **WebSocket**: Gorilla WebSocket
- **Frontend**: HTML5, CSS3, JavaScript (Vanilla)
- **Container**: Docker
- **Deployment**: Multi-platform ready

## 📊 API Endpoints

- `GET /` - Serve HTML frontend
- `GET /ws` - WebSocket endpoint untuk chat
- `GET /health` - Health check endpoint

## 🔒 Security Features

- Origin checking untuk WebSocket
- Connection timeouts
- Error handling yang robust
- Input validation

## 🚀 Performance

- Concurrent WebSocket connections
- Efficient message broadcasting
- Memory-efficient room management
- Fast response times

## 📱 Browser Support

- Chrome 16+
- Firefox 11+
- Safari 7+
- Edge 12+

## 🤝 Contributing

1. Fork repository
2. Buat feature branch
3. Commit changes
4. Push ke branch
5. Buat Pull Request

## 📄 License

MIT License - lihat file LICENSE untuk detail.

## 🆘 Troubleshooting

### Common Issues

1. **Port sudah digunakan**
   ```bash
   # Ganti port di main.go atau set environment variable
   PORT=3000 go run main.go
   ```

2. **WebSocket connection failed**
   - Pastikan server berjalan
   - Check firewall settings
   - Verify URL di browser console

3. **Docker build failed**
   ```bash
   # Clean dan rebuild
   docker system prune -a
   docker build --no-cache -t chat-app .
   ```



Semangat yang belajar!!!!



*By* Ka Gandi (**Software Engineer Magnite Melbourne**)