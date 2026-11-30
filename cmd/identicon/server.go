package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	identicon "github.com/M1chlCZ/identicon-generator-go"
)

const (
	serveDefaultAddr       = "127.0.0.1:8080"
	serveDefaultMaxSize    = 1024
	serveDefaultTimeout    = 10 * time.Second
	serveMinSize           = 16
	serveDefaultSize       = 256
	serveDefaultGrid       = 5
	serveMaxGrid           = 64
	serveDefaultStyle      = "mosaic"
	serveDefaultBackground = "ffffff"
)

type serveConfig struct {
	addr    string
	maxSize int
	timeout time.Duration
}

func (c serveConfig) validate() error {
	if c.addr == "" {
		return errors.New("-addr must not be empty")
	}
	if c.maxSize < serveMinSize {
		return fmt.Errorf("-max-size must be at least %d", serveMinSize)
	}
	if c.timeout <= 0 {
		return errors.New("-timeout must be positive")
	}
	return nil
}

func runServe(args []string) error {
	flags := flag.NewFlagSet("identicon serve", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "usage: identicon serve [flags]")
		flags.PrintDefaults()
	}
	addr := flags.String("addr", serveDefaultAddr, "listen address")
	maxSize := flags.Int("max-size", serveDefaultMaxSize, "largest accepted image size in pixels")
	timeout := flags.Duration("timeout", serveDefaultTimeout, "read, write and shutdown timeout")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}

	config := serveConfig{addr: *addr, maxSize: *maxSize, timeout: *timeout}
	if err := config.validate(); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve(ctx, config)
}

func serve(ctx context.Context, config serveConfig) error {
	listener, err := net.Listen("tcp", config.addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	server := &http.Server{
		Handler:           newIdenticonHandler(config.maxSize),
		ReadHeaderTimeout: config.timeout,
		ReadTimeout:       config.timeout,
		WriteTimeout:      config.timeout,
	}

	fmt.Fprintf(os.Stderr, "identicon: listening on http://%s\n", listener.Addr())

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(listener)
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), config.timeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		server.Close()
		return err
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type identiconHandler struct {
	maxSize int
}

func newIdenticonHandler(maxSize int) http.Handler {
	handler := &identiconHandler{maxSize: maxSize}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/identicon/{name}", handler.handleIdenticon)
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /version", handleVersion)
	return mux
}

func (h *identiconHandler) handleIdenticon(w http.ResponseWriter, r *http.Request) {
	seed, ok := strings.CutSuffix(r.PathValue("name"), ".png")
	if !ok {
		http.NotFound(w, r)
		return
	}
	if seed == "" {
		http.Error(w, "seed must not be empty", http.StatusBadRequest)
		return
	}

	config, err := h.parseConfig(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	img, err := identicon.Render(seed, config)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var buffer bytes.Buffer
	if err := identicon.WritePNG(&buffer, img); err != nil {
		http.Error(w, "could not encode the image", http.StatusInternalServerError)
		return
	}
	document := buffer.Bytes()
	sum := sha256.Sum256(document)
	etag := `"` + hex.EncodeToString(sum[:]) + `"`

	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	if etagMatches(r.Header.Values("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", strconv.Itoa(len(document)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(document)
}

func (h *identiconHandler) parseConfig(query url.Values) (identicon.Config, error) {
	size, err := queryInt(query, "size", min(serveDefaultSize, h.maxSize))
	if err != nil {
		return identicon.Config{}, err
	}
	if size < serveMinSize || size > h.maxSize {
		return identicon.Config{}, fmt.Errorf("size must be between %d and %d", serveMinSize, h.maxSize)
	}

	grid, err := queryInt(query, "grid", serveDefaultGrid)
	if err != nil {
		return identicon.Config{}, err
	}
	if grid < 1 || grid > serveMaxGrid {
		return identicon.Config{}, fmt.Errorf("grid must be between 1 and %d", serveMaxGrid)
	}

	styleName := query.Get("style")
	if styleName == "" {
		styleName = serveDefaultStyle
	}
	style, err := identicon.ParseStyle(styleName)
	if err != nil {
		return identicon.Config{}, fmt.Errorf("style: %w", err)
	}

	gray := false
	switch query.Get("gray") {
	case "", "false":
	case "true":
		gray = true
	default:
		return identicon.Config{}, errors.New("gray must be true or false")
	}

	backgroundName := query.Get("background")
	if backgroundName == "" {
		backgroundName = serveDefaultBackground
	}
	background, err := parseBackground(backgroundName)
	if err != nil {
		return identicon.Config{}, err
	}

	config := identicon.DefaultConfig()
	config.Width = size
	config.Height = size
	config.GridSize = grid
	config.Style = style
	config.Grayscale = gray
	config.Background = background
	return config, nil
}

func queryInt(query url.Values, name string, fallback int) (int, error) {
	value := query.Get(name)
	if value == "" {
		return fallback, nil
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return number, nil
}

func parseBackground(value string) (color.Color, error) {
	value = strings.TrimPrefix(value, "#")
	if len(value) != 6 {
		return nil, errors.New("background must be 6 hex digits")
	}
	number, err := strconv.ParseUint(value, 16, 24)
	if err != nil {
		return nil, errors.New("background must be 6 hex digits")
	}
	return color.RGBA{
		R: uint8(number >> 16),
		G: uint8(number >> 8),
		B: uint8(number),
		A: 255,
	}, nil
}

func etagMatches(values []string, etag string) bool {
	for _, value := range values {
		for _, candidate := range strings.Split(value, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "*" {
				return true
			}
			if strings.TrimPrefix(candidate, "W/") == etag {
				return true
			}
		}
	}
	return false
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func handleVersion(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(version))
}
