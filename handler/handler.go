package handler

import (
	"log"
	"net/http"
	"os"
)

// Webpage request handler
func WebpageHandler(w http.ResponseWriter, r *http.Request) {
	// Set the content type to HTML
	path := "/var/www" + r.URL.Path
	// Read file or get index.html from the current directory
	fileInfo, err := os.Stat(path)
	if err != nil {
		log.Printf("Error getting status of path: %v", err)
		http.Error(w, "Could not find resource", http.StatusNotFound)
		return
	}
	if fileInfo.IsDir() {
		path += "index.html"
	}
	file, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Error reading file: %v", err)
		http.Error(w, "Could not find resource", http.StatusNotFound)
		return
	}
	// Set the correct content type based on the file extension
	switch {
	case path[len(path)-5:] == ".html":
		w.Header().Set("Content-Type", "text/html")
	case path[len(path)-4:] == ".css":
		w.Header().Set("Content-Type", "text/css")
	case path[len(path)-3:] == ".js":
		w.Header().Set("Content-Type", "application/javascript")
	case path[len(path)-4:] == ".png":
		w.Header().Set("Content-Type", "image/png")
	case path[len(path)-4:] == ".jpg", path[len(path)-5:] == ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	default:
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	w.WriteHeader(http.StatusOK)
	w.Write(file)
}
