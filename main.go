package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type ArtworkData struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	ArtistTitle   string `json:"artist_title"`
	DateDisplay   string `json:"date_display"`
	MediumDisplay string `json:"medium_display"`
	Department    string `json:"department_title"`
	ImageID       string `json:"image_id"`
	PlaceOfOrigin string `json:"place_of_origin"`
	ArtworkType   string `json:"artwork_type_title"`
}

type APIResponse struct {
	Data       []ArtworkData `json:"data"`
	Pagination struct {
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"pagination"`
}

type SSEArtwork struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	Date       string `json:"date"`
	Medium     string `json:"medium"`
	Department string `json:"department"`
	Origin     string `json:"origin"`
	Type       string `json:"type"`
	ImageURL   string `json:"imageUrl"`
}

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
}

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	r.Get("/", handleHome)
	r.Get("/events", handleSSE)
	r.Get("/random", handleRandom)
	r.Get("/health", handleHealth)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🎨 Art Pulse running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func fetchRandomArtwork() (*SSEArtwork, error) {
	page := rng.Intn(500) + 1

	url := fmt.Sprintf(
		"https://api.artic.edu/api/v1/artworks?page=%d&limit=1&fields=id,title,artist_title,date_display,medium_display,department_title,image_id,place_of_origin,artwork_type_title",
		page,
	)

	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var apiResp APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, err
	}

	if len(apiResp.Data) == 0 {
		return nil, fmt.Errorf("no artwork found")
	}

	art := apiResp.Data[0]

	if art.ImageID == "" {
		return nil, fmt.Errorf("no image available")
	}

	imageURL := fmt.Sprintf(
		"https://www.artic.edu/iiif/2/%s/full/843,/0/default.jpg",
		art.ImageID,
	)

	return &SSEArtwork{
		ID:         art.ID,
		Title:      coalesce(art.Title, "Untitled"),
		Artist:     coalesce(art.ArtistTitle, "Unknown Artist"),
		Date:       coalesce(art.DateDisplay, "Date unknown"),
		Medium:     coalesce(art.MediumDisplay, "Unknown medium"),
		Department: coalesce(art.Department, "Unknown"),
		Origin:     coalesce(art.PlaceOfOrigin, "Unknown"),
		Type:       coalesce(art.ArtworkType, "Artwork"),
		ImageURL:   imageURL,
	}, nil
}

func coalesce(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func handleSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE not supported", http.StatusInternalServerError)
		return
	}

	sendArtwork(w, flusher)

	ticker := time.NewTicker(8 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sendArtwork(w, flusher)
		case <-r.Context().Done():
			return
		}
	}
}

func sendArtwork(w http.ResponseWriter, flusher http.Flusher) {
	for attempts := 0; attempts < 3; attempts++ {
		artwork, err := fetchRandomArtwork()
		if err != nil {
			log.Printf("Attempt %d failed: %v", attempts+1, err)
			continue
		}

		data, _ := json.Marshal(artwork)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
		return
	}
}

func handleRandom(w http.ResponseWriter, r *http.Request) {
	artwork, err := fetchRandomArtwork()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(artwork)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(htmlTemplate))
	tmpl.Execute(w, nil)
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Art Pulse — Live Art Discovery</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link href="https://fonts.googleapis.com/css2?family=Playfair+Display:wght@400;600;700&family=Inter:wght@300;400;500;600&display=swap" rel="stylesheet">
    <style>
        .font-display { font-family: 'Playfair Display', serif; }
        .font-body { font-family: 'Inter', sans-serif; }
        @keyframes fadeUp { 
            from { opacity: 0; transform: translateY(30px); } 
            to { opacity: 1; transform: translateY(0); } 
        }
        @keyframes shimmer {
            0% { background-position: -200% 0; }
            100% { background-position: 200% 0; }
        }
        @keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.4; } }
        .animate-fadeUp { animation: fadeUp 0.6s ease-out; }
        .pulse-dot { animation: pulse 2s ease-in-out infinite; }
        .shimmer {
            background: linear-gradient(90deg, #292524 25%, #44403c 50%, #292524 75%);
            background-size: 200% 100%;
            animation: shimmer 1.5s infinite;
        }
        .img-loading { filter: blur(10px); transition: filter 0.5s; }
        .img-loaded { filter: blur(0); }
    </style>
</head>
<body class="bg-stone-950 text-stone-100 min-h-screen font-body">
    <!-- Header -->
    <header class="border-b border-stone-800/50 backdrop-blur-xl bg-stone-950/80 sticky top-0 z-50">
        <div class="max-w-7xl mx-auto px-6 py-4">
            <div class="flex items-center justify-between">
                <div class="flex items-center gap-4">
                    <div class="relative">
                        <div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-amber-400 via-orange-500 to-rose-500 flex items-center justify-center shadow-lg shadow-orange-500/20">
                            <span class="text-2xl">🎨</span>
                        </div>
                        <div class="absolute -bottom-1 -right-1 w-4 h-4 bg-emerald-400 rounded-full border-2 border-stone-950 pulse-dot"></div>
                    </div>
                    <div>
                        <h1 class="font-display text-2xl font-bold tracking-tight">Art Pulse</h1>
                        <p class="text-xs text-stone-500 tracking-wide uppercase">Live Art Discovery</p>
                    </div>
                </div>
                <div class="flex items-center gap-6">
                    <div class="hidden sm:flex items-center gap-2 text-sm text-stone-400">
                        <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm1-12a1 1 0 10-2 0v4a1 1 0 00.293.707l2.828 2.829a1 1 0 101.415-1.415L11 9.586V6z"/>
                        </svg>
                        <span id="timer">8</span>s
                    </div>
                    <div class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-stone-900 border border-stone-800">
                        <span class="w-2 h-2 rounded-full bg-emerald-400 pulse-dot"></span>
                        <span class="text-sm text-stone-300" id="status">Connecting...</span>
                    </div>
                </div>
            </div>
        </div>
    </header>

    <!-- Main Content -->
    <main class="max-w-7xl mx-auto px-6 py-10">
        <!-- Artwork Display -->
        <div id="artwork" class="grid lg:grid-cols-5 gap-10">
            <!-- Image Section -->
            <div class="lg:col-span-3">
                <div id="image-container" class="relative aspect-[4/3] bg-stone-900 rounded-3xl overflow-hidden shadow-2xl shadow-black/50">
                    <div class="absolute inset-0 shimmer"></div>
                    <p class="absolute inset-0 flex items-center justify-center text-stone-600">Loading masterpiece...</p>
                </div>
            </div>
            
            <!-- Info Section -->
            <div class="lg:col-span-2 flex flex-col justify-center space-y-8">
                <div id="info-container">
                    <div class="space-y-4">
                        <div class="h-10 w-full shimmer rounded-lg"></div>
                        <div class="h-6 w-2/3 shimmer rounded-lg"></div>
                        <div class="h-4 w-1/2 shimmer rounded-lg"></div>
                    </div>
                </div>
            </div>
        </div>

        <!-- Stats Bar -->
        <div class="mt-12 grid grid-cols-2 sm:grid-cols-4 gap-4">
            <div class="bg-gradient-to-br from-stone-900 to-stone-900/50 border border-stone-800/50 rounded-2xl p-5">
                <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-xl bg-amber-500/10 flex items-center justify-center">
                        <span class="text-amber-400 text-lg">🖼️</span>
                    </div>
                    <div>
                        <div class="text-2xl font-bold text-amber-400" id="count">0</div>
                        <div class="text-xs text-stone-500 uppercase tracking-wide">Artworks</div>
                    </div>
                </div>
            </div>
            <div class="bg-gradient-to-br from-stone-900 to-stone-900/50 border border-stone-800/50 rounded-2xl p-5">
                <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-xl bg-emerald-500/10 flex items-center justify-center">
                        <span class="text-emerald-400 text-lg">👨‍🎨</span>
                    </div>
                    <div>
                        <div class="text-2xl font-bold text-emerald-400" id="artists">0</div>
                        <div class="text-xs text-stone-500 uppercase tracking-wide">Artists</div>
                    </div>
                </div>
            </div>
            <div class="bg-gradient-to-br from-stone-900 to-stone-900/50 border border-stone-800/50 rounded-2xl p-5">
                <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-xl bg-purple-500/10 flex items-center justify-center">
                        <span class="text-purple-400 text-lg">🏛️</span>
                    </div>
                    <div>
                        <div class="text-2xl font-bold text-purple-400" id="depts">0</div>
                        <div class="text-xs text-stone-500 uppercase tracking-wide">Departments</div>
                    </div>
                </div>
            </div>
            <div class="bg-gradient-to-br from-stone-900 to-stone-900/50 border border-stone-800/50 rounded-2xl p-5">
                <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-xl bg-rose-500/10 flex items-center justify-center">
                        <span class="text-rose-400 text-lg">🌍</span>
                    </div>
                    <div>
                        <div class="text-2xl font-bold text-rose-400" id="origins">0</div>
                        <div class="text-xs text-stone-500 uppercase tracking-wide">Origins</div>
                    </div>
                </div>
            </div>
        </div>

        <!-- History Gallery -->
        <div class="mt-16">
            <div class="flex items-center justify-between mb-6">
                <h2 class="font-display text-xl text-stone-300">Recently Discovered</h2>
                <span class="text-sm text-stone-600">Last 8 artworks</span>
            </div>
            <div id="history" class="grid grid-cols-4 sm:grid-cols-8 gap-3">
                <!-- History items will be added here -->
            </div>
        </div>
    </main>

    <!-- Footer -->
    <footer class="border-t border-stone-900 mt-20 py-8">
        <div class="max-w-7xl mx-auto px-6 text-center">
            <p class="text-stone-600 text-sm">
                Data from <a href="https://www.artic.edu/open-access/public-api" target="_blank" class="text-amber-500 hover:text-amber-400 transition-colors">Art Institute of Chicago</a> • 
                Built with Go + SSE + Tailwind
            </p>
        </div>
    </footer>

    <script>
        let count = 0;
        const artists = new Set();
        const depts = new Set();
        const origins = new Set();
        let timer = 8;
        let timerInterval;

        function startTimer() {
            clearInterval(timerInterval);
            timer = 8;
            document.getElementById('timer').textContent = timer;
            timerInterval = setInterval(() => {
                timer = Math.max(0, timer - 1);
                document.getElementById('timer').textContent = timer;
            }, 1000);
        }

        function updateArtwork(art) {
            count++;
            artists.add(art.artist);
            depts.add(art.department);
            origins.add(art.origin);

            document.getElementById('count').textContent = count;
            document.getElementById('artists').textContent = artists.size;
            document.getElementById('depts').textContent = depts.size;
            document.getElementById('origins').textContent = origins.size;

            // Update image
            const imgContainer = document.getElementById('image-container');
            imgContainer.innerHTML = '<img id="main-image" src="' + art.imageUrl + '" alt="' + art.title + '" class="w-full h-full object-contain img-loading animate-fadeUp" onload="this.classList.remove(\'img-loading\'); this.classList.add(\'img-loaded\')" onerror="this.src=\'https://placehold.co/800x600/1c1917/a8a29e?text=Image+Unavailable\'">';

            // Update info
            const infoContainer = document.getElementById('info-container');
            infoContainer.innerHTML = 
                '<div class="animate-fadeUp space-y-6">' +
                    '<div>' +
                        '<span class="inline-block px-3 py-1 rounded-full text-xs font-medium bg-stone-800 text-stone-400 mb-4">' + art.type + '</span>' +
                        '<h2 class="font-display text-3xl sm:text-4xl font-bold leading-tight text-white">' + art.title + '</h2>' +
                        '<p class="text-xl text-amber-400 mt-3 font-medium">' + art.artist + '</p>' +
                        '<p class="text-stone-500 mt-1">' + art.date + '</p>' +
                    '</div>' +
                    '<div class="grid grid-cols-2 gap-4">' +
                        '<div class="bg-stone-900/50 border border-stone-800/50 rounded-xl p-4">' +
                            '<p class="text-xs text-stone-500 uppercase tracking-wider mb-1">Origin</p>' +
                            '<p class="text-stone-200 font-medium">' + art.origin + '</p>' +
                        '</div>' +
                        '<div class="bg-stone-900/50 border border-stone-800/50 rounded-xl p-4">' +
                            '<p class="text-xs text-stone-500 uppercase tracking-wider mb-1">Department</p>' +
                            '<p class="text-stone-200 font-medium text-sm">' + art.department + '</p>' +
                        '</div>' +
                    '</div>' +
                    '<div class="bg-stone-900/50 border border-stone-800/50 rounded-xl p-4">' +
                        '<p class="text-xs text-stone-500 uppercase tracking-wider mb-1">Medium</p>' +
                        '<p class="text-stone-300 text-sm leading-relaxed">' + art.medium + '</p>' +
                    '</div>' +
                    '<a href="https://www.artic.edu/artworks/' + art.id + '" target="_blank" class="inline-flex items-center gap-2 bg-gradient-to-r from-amber-500 to-orange-500 hover:from-amber-400 hover:to-orange-400 text-stone-900 font-semibold px-6 py-3 rounded-xl transition-all shadow-lg shadow-amber-500/20 hover:shadow-amber-500/30">' +
                        '<span>View at Museum</span>' +
                        '<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"/></svg>' +
                    '</a>' +
                '</div>';

            // Add to history
            const history = document.getElementById('history');
            const historyItem = document.createElement('div');
            historyItem.className = 'animate-fadeUp';
            historyItem.innerHTML = '<img src="' + art.imageUrl + '" alt="' + art.title + '" class="w-full aspect-square object-cover rounded-xl opacity-50 hover:opacity-100 transition-all cursor-pointer hover:scale-105 border border-transparent hover:border-amber-500/50" title="' + art.title + ' — ' + art.artist + '">';
            history.insertBefore(historyItem, history.firstChild);
            while (history.children.length > 8) {
                history.removeChild(history.lastChild);
            }

            startTimer();
        }

        function connect() {
            const es = new EventSource('/events');

            es.onopen = () => {
                document.getElementById('status').textContent = 'Streaming';
            };

            es.onmessage = (e) => {
                try {
                    const art = JSON.parse(e.data);
                    updateArtwork(art);
                } catch (err) {
                    console.error('Parse error:', err);
                }
            };

            es.onerror = () => {
                document.getElementById('status').textContent = 'Reconnecting...';
                es.close();
                setTimeout(connect, 3000);
            };
        }

        connect();
        startTimer();
    </script>
</body>
</html>`
