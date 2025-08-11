package proxy

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"github.com/mekhushi/platypusx/internal/utils"
	"sync"
	"time"
)

type Proxy struct {
	cache     *utils.Cache
	verbose   bool
	logger    *utils.Logger
	cacheLock sync.RWMutex
}

func NewProxy(cacheSize int, verbose bool, logger *utils.Logger) *Proxy {
	return &Proxy{
		cache:   utils.NewCache(cacheSize),
		verbose: verbose,
		logger:  logger,
	}
}

func (p *Proxy) Start(port int) error {
	http.HandleFunc("/", p.handleRequest)
	addr := fmt.Sprintf(":%d", port)
	return http.ListenAndServe(addr, nil)
}

func (p *Proxy) handleRequest(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("url")
	if target == "" {
		fmt.Fprintln(w, "PlatypusX proxy is running! Use ?url=http://example.com to fetch a page.")
		return
	}

	p.cacheLock.RLock()
	if data, found := p.cache.Get(target); found {
		p.cacheLock.RUnlock()
		p.logger.Log("Serving from cache: %s", target)
		w.Write(data.([]byte))
		return
	}
	p.cacheLock.RUnlock()

	parsedURL, err := url.Parse(target)
	if err != nil {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	resp, err := http.Get(parsedURL.String())
	if err != nil {
		http.Error(w, "Failed to fetch target: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read target response", http.StatusInternalServerError)
		return
	}

	p.cacheLock.Lock()
	p.cache.Set(target, body, 5*time.Minute)
	p.cacheLock.Unlock()

	p.logger.Log("Fetched fresh: %s", target)
	w.Write(body)
}
