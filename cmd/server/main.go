package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/yogesh3042/jukebox/internal/config"
	"github.com/yogesh3042/jukebox/internal/database"
	"github.com/yogesh3042/jukebox/internal/party"
	"github.com/yogesh3042/jukebox/internal/song"
	"github.com/yogesh3042/jukebox/internal/vote"
	"github.com/yogesh3042/jukebox/internal/websocket"
	"github.com/yogesh3042/jukebox/internal/youtube"
)

func main() {

	// ---------------------------------------------------------
	// Load environment
	// ---------------------------------------------------------

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// ---------------------------------------------------------
	// Database
	// ---------------------------------------------------------

	db, err := database.New(
		context.Background(),
		cfg.DatabaseURL,
	)
	if err != nil {
		log.Fatal("database connection failed:", err)
	}

	defer db.Close()

	log.Println("database connected")

	// ---------------------------------------------------------
	// Repositories
	// ---------------------------------------------------------

	partyRepository := party.NewRepository(db.Pool)

	songRepository := song.NewRepository(db.Pool)

	voteRepository := vote.NewRepository(db.Pool)

	// ---------------------------------------------------------
	// Services
	// ---------------------------------------------------------

	partyService := party.NewService(
		partyRepository,
		songRepository,
	)

	songService := song.NewService(
		songRepository,
		partyRepository,
	)

	voteService := vote.NewService(
		voteRepository,
		partyRepository,
	)

	// ---------------------------------------------------------
	// Handlers
	// ---------------------------------------------------------

	partyHandler := party.NewHandler(
		partyService,
	)

	// Create an adapter for partyService to implement song.PartyService interface
	partyServiceAdapter := &partyServiceAdapter{svc: partyService}

	songHandler := song.NewHandlerWithPartyService(
		songService,
		partyServiceAdapter,
	)

	voteHandler := vote.NewHandler(
		voteService,
	)

	// ---------------------------------------------------------
	// YouTube
	// ---------------------------------------------------------

	youtubeClient := youtube.NewClient(
		cfg.YouTubeAPIKey,
	)

	youtubeHandler := youtube.NewHandler(
		youtubeClient,
	)

	// ---------------------------------------------------------
	// WebSocket
	// ---------------------------------------------------------

	wsHub := websocket.NewHub()

	wsHandler := websocket.NewHandler(
		wsHub,
	)

	// ---------------------------------------------------------
	// HTTP Router
	// ---------------------------------------------------------

	mux := http.NewServeMux()

	// ---------------------------------------------------------
	// Health
	// ---------------------------------------------------------

	mux.HandleFunc(
		"/health",
		func(w http.ResponseWriter, r *http.Request) {

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			_ = json.NewEncoder(w).Encode(
				map[string]string{
					"status": "ok",
				},
			)
		},
	)

	// ---------------------------------------------------------
	// Frontend
	// ---------------------------------------------------------

	mux.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(
				http.Dir("web/static"),
			),
		),
	)

	mux.HandleFunc(
		"/party.html",
		func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodGet {
				http.Error(
					w,
					"method not allowed",
					http.StatusMethodNotAllowed,
				)
				return
			}

			http.Redirect(
				w,
				r,
				"/player.html?"+r.URL.RawQuery,
				http.StatusFound,
			)
		},
	)

	mux.HandleFunc(
		"/player.html",
		func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodGet {
				http.Error(
					w,
					"method not allowed",
					http.StatusMethodNotAllowed,
				)
				return
			}

			http.ServeFile(
				w,
				r,
				"web/templates/player.html",
			)
		},
	)

	mux.HandleFunc(
		"/sample.html",
		func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodGet {
				http.Error(
					w,
					"method not allowed",
					http.StatusMethodNotAllowed,
				)
				return
			}

			http.ServeFile(
				w,
				r,
				"web/templates/sample.html",
			)
		},
	)

	mux.HandleFunc(
		"/",
		func(w http.ResponseWriter, r *http.Request) {

			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}

			http.ServeFile(
				w,
				r,
				"web/templates/index.html",
			)
		},
	)

	// ---------------------------------------------------------
	// Party APIs
	//
	// POST /api/parties
	// POST /api/parties/join
	// GET  /api/parties/{code}
	// GET  /api/parties/{code}/queue
	// GET  /api/parties/{code}/current
	// POST /api/parties/{code}/next
	// POST /api/parties/{code}/songs
	// ---------------------------------------------------------

	mux.HandleFunc(
		"/api/parties",
		func(w http.ResponseWriter, r *http.Request) {

			if r.Method == http.MethodPost {
				partyHandler.CreateParty(
					w,
					r,
				)
				return
			}

			http.NotFound(w, r)
		},
	)

	mux.HandleFunc(
		"/api/parties/join",
		func(w http.ResponseWriter, r *http.Request) {

			if r.Method == http.MethodPost {
				partyHandler.JoinParty(
					w,
					r,
				)
				return
			}

			http.NotFound(w, r)
		},
	)

	mux.HandleFunc(
		"/api/parties/",
		func(w http.ResponseWriter, r *http.Request) {

			path := strings.TrimPrefix(
				r.URL.Path,
				"/api/parties/",
			)

			path = strings.Trim(
				path,
				"/",
			)

			parts := strings.Split(
				path,
				"/",
			)

			if len(parts) == 0 || parts[0] == "" {
				http.NotFound(w, r)
				return
			}

			partyCode := parts[0]

			if len(parts) == 2 &&
				parts[1] == "toggle" {

				partyHandler.ToggleSamplePage(
					w,
					r,
				)

				return
			}

			// ---------------------------------------------
			// /api/parties/{code}/playback
			// ---------------------------------------------

			if len(parts) == 2 &&
				parts[1] == "playback" {

				if r.Method != http.MethodPost {
					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
					return
				}

				songHandler.Playback(
					w,
					r,
				)

				return
			}

			// ---------------------------------------------
			// /api/parties/{code}/play
			// ---------------------------------------------

			if len(parts) == 2 &&
				parts[1] == "play" {

				if r.Method != http.MethodPost {
					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
					return
				}

				songHandler.StartSong(
					w,
					r,
				)

				return
			}

			// ---------------------------------------------
			// /api/parties/{code}/songs
			// ---------------------------------------------

			if len(parts) == 2 &&
				parts[1] == "songs" {

				if r.Method != http.MethodPost {
					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
					return
				}

				songHandler.AddSong(
					w,
					r,
				)

				return
			}

			if len(parts) == 3 &&
				parts[1] == "songs" {

				songHandler.RemoveSong(w, r)
				return
			}

			// ---------------------------------------------
			// /api/parties/{code}/queue
			// ---------------------------------------------

			if len(parts) == 2 &&
				parts[1] == "queue" {

				if r.Method != http.MethodGet {
					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
					return
				}

				songHandler.GetQueue(
					w,
					r,
				)

				return
			}

			// ---------------------------------------------
			// /api/parties/{code}/current
			// ---------------------------------------------

			if len(parts) == 2 &&
				parts[1] == "current" {

				if r.Method != http.MethodGet {
					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
					return
				}

				songHandler.CurrentSong(
					w,
					r,
				)

				return
			}

			// ---------------------------------------------
			// /api/parties/{code}/next
			// ---------------------------------------------

			if len(parts) == 2 &&
				parts[1] == "next" {

				if r.Method != http.MethodPost {
					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
					return
				}

				songHandler.StartNext(
					w,
					r,
				)

				return
			}

			// ---------------------------------------------
			// /api/parties/{code}
			// ---------------------------------------------

			if len(parts) == 1 {

				if r.Method != http.MethodGet {
					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
					return
				}

				partyHandler.GetPartyDetails(
					w,
					r,
				)

				return
			}

			http.NotFound(w, r)

			_ = partyCode
		},
	)

	// ---------------------------------------------------------
	// Song APIs
	//
	// POST /api/songs/{songID}/vote
	// ---------------------------------------------------------

	mux.HandleFunc(
		"/api/songs/",
		func(w http.ResponseWriter, r *http.Request) {

			path := strings.TrimPrefix(
				r.URL.Path,
				"/api/songs/",
			)

			parts := strings.Split(
				strings.Trim(path, "/"),
				"/",
			)

			if len(parts) == 2 &&
				parts[1] == "vote" {

				voteHandler.Vote(
					w,
					r,
				)

				return
			}

			http.NotFound(w, r)
		},
	)

	// ---------------------------------------------------------
	// YouTube Search
	//
	// GET /api/search/youtube?q=...
	// ---------------------------------------------------------

	mux.HandleFunc(
		"/api/search/youtube",
		func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodGet {
				http.Error(
					w,
					"method not allowed",
					http.StatusMethodNotAllowed,
				)
				return
			}

			youtubeHandler.Search(
				w,
				r,
			)
		},
	)

	// ---------------------------------------------------------
	// WebSocket
	//
	// /ws/parties/{partyCode}
	// ---------------------------------------------------------

	mux.Handle(
		"/ws/parties/",
		wsHandler,
	)

	// ---------------------------------------------------------
	// Server
	// ---------------------------------------------------------

	port := cfg.Port

	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           loggingMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Println(
		"Jukebox server running on http://localhost:" + port,
	)

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}

}

// ---------------------------------------------------------
// Logging middleware
// ---------------------------------------------------------

func loggingMiddleware(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(
		func(
			w http.ResponseWriter,
			r *http.Request,
		) {

			start := time.Now()

			next.ServeHTTP(w, r)

			log.Printf(
				"%s %s %s",
				r.Method,
				r.URL.Path,
				time.Since(start),
			)
		},
	)
}

// ---------------------------------------------------------
// PartyServiceAdapter - adapts party.Service to song.PartyService
// ---------------------------------------------------------

type partyServiceAdapter struct {
	svc *party.Service
}

func (a *partyServiceAdapter) GetPartyDetails(
	ctx context.Context,
	partyCode string,
) (interface{}, error) {
	return a.svc.GetPartyDetails(ctx, partyCode)
}
