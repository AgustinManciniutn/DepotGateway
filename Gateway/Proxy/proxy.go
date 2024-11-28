package proxyHandler

import (
	"fmt"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type Proxy struct {
	BaseUri    string
	UriOptions URIOptions
	upgrader   websocket.Upgrader
}

type URIOptions struct {
	Scheme   string
	Host     string
	Port     int
	BasePath string
}

func buildUri(scheme string, domain string, port int, basePath string) string {
	return scheme + "://" + domain + ":" + strconv.Itoa(port) + basePath
}

func buildUriWithOptions(options *URIOptions) string {
	return options.Scheme + "://" + options.Host + ":" + strconv.Itoa(options.Port) + options.BasePath
}

func New(uriOptions URIOptions) *Proxy {
	baseUri := buildUriWithOptions(&uriOptions)
	return &Proxy{
		UriOptions: uriOptions,
		BaseUri:    baseUri,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
			ReadBufferSize:  32768,
			WriteBufferSize: 32768,
			// Enable compression
			EnableCompression: true,
		},
	}
}

func (s *Proxy) MiddlewareHandler(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.ProxyHandler(w, r)
	})
}

func (s *Proxy) ProxyHandler(w http.ResponseWriter, r *http.Request) {
	// Special handling for SignalR negotiation
	//strings.ToLower(r.Header.Get("Upgrade")) == "websocket"
	if strings.ToLower(r.Header.Get("Upgrade")) == "websocket" {
		if isWebSocketRequest(r) {
			s.handleSignalRWebSocket(w, r)
			return
		}
		// Handle SignalR HTTP requests (negotiation, long-polling)
		s.handleSignalRHTTP(w, r)
		return
	}

	// Regular HTTP handling
	s.handleHTTP(w, r)
}

func (s *Proxy) handleSignalRWebSocket(w http.ResponseWriter, r *http.Request) {

	//todo: handle if there's Upgrade header, insufficient headers, should not happen.
	if strings.ToLower(r.Header.Get("Upgrade")) != "websocket" {
		//todo: handle invalid.
	}

	var scheme string
	if r.TLS != nil {
		scheme = "wss"
	} else {
		scheme = "ws"
	}

	if strings.Contains(r.URL.Path, "_blazor") && r.URL.Scheme == "wss" {
	}
	backendURL := buildUri(scheme, s.UriOptions.Host, s.UriOptions.Port, s.UriOptions.BasePath+r.URL.Path)

	// Copy headers for backend connection
	header := http.Header{}
	copyHeaderToHeader(header, r.Header)

	// Connect to backend first
	backendConn, resp, err := websocket.DefaultDialer.Dial(backendURL, header)
	if err != nil {
		fmt.Printf("Backend connection failed: %v\n", err)
		if resp != nil {
			// Copy error response from backend
			for k, v := range resp.Header {
				w.Header()[k] = v
			}
			w.WriteHeader(resp.StatusCode)
			io.Copy(w, resp.Body)
		} else {
			http.Error(w, "Failed to connect to backend", http.StatusBadGateway)
		}
		return
	}
	defer backendConn.Close()

	// Upgrade client connection
	clientConn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Client upgrade failed: %v\n", err)
		return
	}
	defer clientConn.Close()

	// Set larger message size limits for SignalR
	clientConn.SetReadLimit(64 * 1024) // 64KB
	backendConn.SetReadLimit(64 * 1024)

	errorChan := make(chan error, 2)

	// Forward client -> backend
	go func() {
		for {
			messageType, message, err := clientConn.ReadMessage()
			if err != nil {
				errorChan <- err
				return
			}
			err = backendConn.WriteMessage(messageType, message)
			if err != nil {
				errorChan <- err
				return
			}
		}
	}()

	// Forward backend -> client
	go func() {
		for {
			messageType, message, err := backendConn.ReadMessage()
			if err != nil {
				errorChan <- err
				return
			}
			err = clientConn.WriteMessage(messageType, message)
			if err != nil {
				errorChan <- err
				return
			}
		}
	}()

	// Wait for either connection to close
	<-errorChan
}

var excludedHeaders = map[string]bool{
	"Sec-Websocket-Key":        true,
	"Sec-Websocket-Extensions": true,
	"Sec-Websocket-Version":    true,
	"Upgrade":                  true,
	"Connection":               true,
}

func (s *Proxy) handleSignalRHTTP(w http.ResponseWriter, r *http.Request) {

	// Create backend URL
	backendURL := s.BaseUri + r.URL.Path
	if r.URL.RawQuery != "" {
		backendURL += "?" + r.URL.RawQuery
	}

	// Create backend request
	req, err := http.NewRequest(r.Method, backendURL, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	copyHeaderToHeader(req.Header, r.Header)

	// Perform request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyHeaderToHeader(w.Header(), resp.Header)

	// Copy status and body
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func (s *Proxy) handleHTTP(w http.ResponseWriter, r *http.Request) {
	// Create backend URL
	backendURL := s.BaseUri + r.URL.Path
	if r.URL.RawQuery != "" {
		backendURL += "?" + r.URL.RawQuery
	}

	// Create backend request
	req, err := http.NewRequest(r.Method, backendURL, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Copy headers
	for k, v := range r.Header {
		req.Header[k] = v
	}

	copyHeaderToHeader(req.Header, r.Header)

	// Perform request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Could not reach our servers, try again later!", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyHeaderToHeader(w.Header(), resp.Header)
	// Copy status and body
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func isWebSocketRequest(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket") &&
		strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade")
}

func copyHeaderToHeader(header http.Header, sourceHeader http.Header) {
	// Copy response headers
	for k, v := range sourceHeader {
		if excludedHeaders[k] {
			continue // Skip excluded headers
		}
		header[k] = v
	}
}
