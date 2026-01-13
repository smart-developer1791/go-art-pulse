# 🎨 Art Pulse

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![SSE](https://img.shields.io/badge/SSE-Real--time-FF6B6B?style=for-the-badge&logo=lightning&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-CSS-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![Render](https://img.shields.io/badge/Render-Deployed-46E3B7?style=for-the-badge&logo=render&logoColor=white)

> **Real-time art discovery streaming from the Art Institute of Chicago**

Discover masterpieces from one of the world's greatest art museums. New artwork streamed every 8 seconds via Server-Sent Events.

## ✨ Features

- 🖼️ **Live Art Stream** — New masterpiece every 8 seconds
- 🏛️ **World-Class Collection** — 300,000+ artworks from Art Institute of Chicago
- 📊 **Discovery Stats** — Track artworks seen and unique artists
- 🕐 **History Gallery** — Previously discovered pieces
- 🔗 **Direct Links** — View full details on museum website
- 📱 **Responsive Design** — Beautiful on all devices

## 🛠️ Tech Stack

| Layer | Technology |
|-------|------------|
| **Backend** | Go 1.21+ with Chi Router |
| **Streaming** | Server-Sent Events (SSE) |
| **Frontend** | Tailwind CSS |
| **API** | Art Institute of Chicago Public API |
| **Fonts** | Playfair Display + Inter |

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-art-pulse
cd go-art-pulse
```

Initialize dependencies and run:

```bash
go mod tidy
go run .
```

Open browser:

```text
http://localhost:8080
```

## 📁 Project Structure

```text
go-art-pulse/
├── main.go           # Server, SSE handler, API client
├── go.mod            # Go module definition
├── render.yaml       # Render deployment config
├── .gitignore        # Git ignore rules
└── README.md         # Documentation
```

## 🌐 API Reference

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Main application UI |
| GET | `/events` | SSE stream of artworks |
| GET | `/random` | Single random artwork JSON |

### SSE Event Format

```json
{
  "id": 27992,
  "title": "A Sunday on La Grande Jatte",
  "artist": "Georges Seurat",
  "date": "1884-86",
  "medium": "Oil on canvas",
  "department": "Painting and Sculpture",
  "origin": "France",
  "imageUrl": "https://www.artic.edu/iiif/2/..."
}
```

## 🔧 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |

## 📖 Data Source

This project uses the [Art Institute of Chicago Public API](https://api.artic.edu/docs/):

- **Free** — No API key required
- **Open Access** — CC0 licensed images
- **Rich Data** — Artist, date, medium, dimensions, provenance
- **High Quality** — IIIF image server for optimal delivery

## 🎨 Featured Departments

- Painting and Sculpture of Europe
- American Art
- Asian Art
- Contemporary Art
- Photography
- Prints and Drawings
- Textiles

## 📊 Performance

- **Initial Load** — **<100ms** server response
- **SSE Latency** — Real-time streaming
- **Memory** — ~15MB runtime
- **API Calls** — 1 request per 8 seconds per client

## 🙏 Acknowledgments

- [Art Institute of Chicago](https://www.artic.edu/) for their amazing open API
- [Chi Router](https://github.com/go-chi/chi) for elegant Go routing
- [Tailwind CSS](https://tailwindcss.com/) for utility-first styling

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
