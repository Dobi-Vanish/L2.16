package downloader

import (
	"L2.16/internal/parser"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Downloader struct {
	maxDepth  int
	outputDir string
	visited   sync.Map
	client    *http.Client
	baseURL   *url.URL
	mu        sync.Mutex
}

func NewDownloader(maxDepth int, outputDir string) *Downloader {
	return &Downloader{
		maxDepth:  maxDepth,
		outputDir: outputDir,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (d *Downloader) Start(startURL string) error {
	parsedURL, err := url.Parse(startURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	d.baseURL = parsedURL

	return d.downloadRecursive(startURL, 0)
}

func (d *Downloader) downloadRecursive(currentURL string, currentDepth int) error {
	// Проверяем глубину рекурсии
	if currentDepth > d.maxDepth {
		return nil
	}

	// Проверяем, не посещали ли мы уже этот URL
	if _, visited := d.visited.Load(currentURL); visited {
		return nil
	}
	d.visited.Store(currentURL, true)

	fmt.Printf("Downloading: %s (depth: %d)\n", currentURL, currentDepth)

	// Скачиваем ресурс
	content, contentType, err := d.downloadResource(currentURL)
	if err != nil {
		log.Printf("Failed to download %s: %v", currentURL, err)
		return nil
	}

	// Сохраняем файл
	localPath, err := d.saveToFile(currentURL, content, contentType)
	if err != nil {
		log.Printf("Failed to save %s: %v", currentURL, err)
		return nil
	}

	// Если это HTML, парсим и рекурсивно скачиваем ссылки
	if strings.Contains(contentType, "text/html") {
		baseURL, _ := url.Parse(currentURL)
		links, resources, err := parser.ParseHTML(content, baseURL)
		if err != nil {
			log.Printf("Failed to parse HTML %s: %v", currentURL, err)
			return nil
		}

		// Скачиваем ресурсы (CSS, JS, изображения)
		for _, resourceURL := range resources {
			go func(url string) {
				d.downloadRecursive(url, currentDepth)
			}(resourceURL)
		}

		// Скачиваем ссылки на другие страницы
		for _, link := range links {
			go func(url string) {
				d.downloadRecursive(url, currentDepth+1)
			}(link)
		}

		// Обновляем HTML с локальными путями
		modifiedHTML := parser.UpdateLinksToLocal(content, baseURL, d.outputDir)
		err = os.WriteFile(localPath, modifiedHTML, 0644)
		if err != nil {
			log.Printf("Failed to update HTML %s: %v", localPath, err)
		}
	}

	return nil
}

func (d *Downloader) downloadResource(resourceURL string) ([]byte, string, error) {
	resp, err := d.client.Get(resourceURL)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	return content, resp.Header.Get("Content-Type"), nil
}

func (d *Downloader) saveToFile(resourceURL string, content []byte, contentType string) (string, error) {
	parsedURL, err := url.Parse(resourceURL)
	if err != nil {
		return "", err
	}

	// Создаем локальный путь
	localPath := d.urlToLocalPath(parsedURL, contentType)

	// Создаем директорию, если нужно
	dir := filepath.Dir(localPath)
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		return "", err
	}

	// Сохраняем файл
	err = os.WriteFile(localPath, content, 0644)
	if err != nil {
		return "", err
	}

	return localPath, nil
}

func (d *Downloader) urlToLocalPath(parsedURL *url.URL, contentType string) string {
	// Получаем путь из URL
	urlPath := parsedURL.Path
	if urlPath == "" || strings.HasSuffix(urlPath, "/") {
		urlPath = path.Join(urlPath, "index.html")
	}

	// Добавляем расширение, если его нет
	ext := filepath.Ext(urlPath)
	if ext == "" {
		if strings.Contains(contentType, "text/css") {
			urlPath += ".css"
		} else if strings.Contains(contentType, "javascript") {
			urlPath += ".js"
		} else if strings.Contains(contentType, "image/") {
			// Определяем расширение по Content-Type
			switch {
			case strings.Contains(contentType, "jpeg") || strings.Contains(contentType, "jpg"):
				urlPath += ".jpg"
			case strings.Contains(contentType, "png"):
				urlPath += ".png"
			case strings.Contains(contentType, "gif"):
				urlPath += ".gif"
			case strings.Contains(contentType, "svg"):
				urlPath += ".svg"
			}
		}
	}

	// Создаем полный локальный путь
	fullPath := filepath.Join(d.outputDir, parsedURL.Host, urlPath)

	// Очищаем путь от небезопасных символов
	fullPath = filepath.Clean(fullPath)

	return fullPath
}
