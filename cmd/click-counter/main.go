package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/niquet/otel-metrics-poc/internal/handler"
	"github.com/niquet/otel-metrics-poc/pkg/server"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	healthy int32 = 1 // Start in healthy state
	clicks  int64     // Counter for clicks
	logger  *zap.Logger
)

func main() {
	// Configure zap logger
	config := zap.NewProductionConfig()
	if os.Getenv("ENV") != "production" {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	var err error
	logger, err = config.Build()
	if err != nil {
		fmt.Printf("failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("initializing server",
		zap.String("phase", "init"),
		zap.String("component", "server"),
	)

	fs := http.FileServer(http.Dir("./static"))
	router := http.NewServeMux()
	router.Handle("/static/", http.StripPrefix("/static/", fs))
	router.HandleFunc("/", homeHandler)

	router.HandleFunc("/health", healthCheckHandler)

	clickHandler, err := handler.NewClickHandler(&clicks, logger)
	if err != nil {
		logger.Error("server failed",
			zap.String("phase", "init"),
			zap.String("component", "click_handler"),
			zap.Error(err),
		)
		os.Exit(1)
	}
	router.Handle("/api/v1/click", clickHandler)

	srv := server.New(
		server.WithAddr(":3000"),
		server.WithHandler(router),
		server.WithReadTimeout(5*time.Second),
		server.WithWriteTimeout(10*time.Second),
		server.WithIdleTimeout(15*time.Second),
	)

	var wg sync.WaitGroup
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Server goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		logger.Info("starting server",
			zap.String("phase", "runtime"),
			zap.String("address", srv.Addr),
		)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed",
				zap.String("phase", "runtime"),
				zap.String("event", "listen_error"),
				zap.Error(err),
			)
		}
	}()

	// Shutdown goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-quit
		if isatty.IsTerminal(os.Stdout.Fd()) {
			fmt.Printf("\r") // Hide ^C
		}

		logger.Info("received shutdown signal",
			zap.String("phase", "shutdown"),
			zap.String("event", "signal_received"),
		)

		atomic.StoreInt32(&healthy, 0)
		if err := gracefulShutdown(srv, 10*time.Second); err != nil {
			logger.Error("graceful shutdown failed",
				zap.String("phase", "shutdown"),
				zap.String("event", "shutdown_error"),
				zap.Error(err),
			)
		}
	}()

	wg.Wait()
	logger.Info("server shutdown complete",
		zap.String("phase", "shutdown"),
		zap.String("event", "completed"),
	)
}

// Home page handler to display the click count
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	clickCount := atomic.LoadInt64(&clicks) // Safely load the click count
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>Click Counter</title>
    <style>
        body {
            font-family: "Roboto", "Helvetica", "Arial", sans-serif;
            text-align: center;
            margin: 0;
            padding: 0;
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            height: 100vh;
            cursor: pointer;
        }
        .image-container {
            display: block;
            margin-left: auto;
            margin-right: auto;
            width: 300px;
        }
        .grot-image {
            display: block;
            width: 100%%;
            height: auto;
        }
        .counter {
            font-weight: 600;
            font-size: 24px;
            margin-top: 20px;
            color: #333;
        }
        
        /* Shake animation */
        @keyframes shake {
            0%% { transform: translate(1px, 1px) rotate(0deg); }
            10%% { transform: translate(-1px, -2px) rotate(-1deg); }
            20%% { transform: translate(-3px, 0px) rotate(1deg); }
            30%% { transform: translate(3px, 2px) rotate(0deg); }
            40%% { transform: translate(1px, -1px) rotate(1deg); }
            50%% { transform: translate(-1px, 2px) rotate(-1deg); }
            60%% { transform: translate(-3px, 1px) rotate(0deg); }
            70%% { transform: translate(3px, 1px) rotate(-1deg); }
            80%% { transform: translate(-1px, -1px) rotate(1deg); }
            90%% { transform: translate(1px, 2px) rotate(0deg); }
            100%% { transform: translate(1px, -2px) rotate(-1deg); }
        }
        
        .shake {
            animation: shake 0.5s;
        }
    </style>
</head>
<body>
    <div class="image-container" id="grot-container">
        <img src="/static/grot.svg" alt="Grot Character" class="grot-image" id="grot-image">
    </div>
    <div class="counter" id="click-counter">Clicks: %d</div>

    <script>
        document.addEventListener('DOMContentLoaded', function() {
            const body = document.body;
            const grotImage = document.getElementById('grot-image');
            const clickCounter = document.getElementById('click-counter');
            
            body.addEventListener('click', function() {
                // Make AJAX request to increment counter
                fetch('/api/v1/click', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    }
                })
                .then(response => response.json())
                .then(data => {
                    // Update counter text
                    clickCounter.textContent = 'Clicks: ' + data.clicks;
                    
                    // Add shake animation
                    grotImage.classList.add('shake');
                    
                    // Remove animation class after it completes
                    setTimeout(function() {
                        grotImage.classList.remove('shake');
                    }, 500);
                })
                .catch(error => console.error('Error:', error));
            });
        });
    </script>
</body>
</html>`, clickCount)
	w.Write([]byte(html))
}

// Health check handler
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if atomic.LoadInt32(&healthy) == 1 {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
		return
	}
	w.WriteHeader(http.StatusServiceUnavailable)
	w.Write([]byte(`{"status":"unhealthy"}`))
}

// Graceful shutdown function
func gracefulShutdown(server *http.Server, timeout time.Duration) error {
	const operation = "server.shutdown"
	logger.Info("initiating graceful shutdown",
		zap.String("phase", "shutdown"),
		zap.String("event", "started"),
		zap.String("address", server.Addr),
		zap.Duration("timeout", timeout),
	)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	server.SetKeepAlivesEnabled(false)

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("%s: %w (address: %s, timeout: %s)",
			operation, err, server.Addr, timeout)
	}

	logger.Info("graceful shutdown completed",
		zap.String("phase", "shutdown"),
		zap.String("event", "completed"),
		zap.String("address", server.Addr),
	)
	return nil
}
