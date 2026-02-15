package worker

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
)

// skipExtensions contains file extensions that should not be crawled
// (binary downloads, media, installers, etc.).
var skipExtensions = map[string]bool{
	// Archives & compressed
	".tar.gz": true, ".tgz": true, ".zip": true, ".gz": true,
	".bz2": true, ".xz": true, ".7z": true, ".rar": true,
	// Installers & packages
	".msi": true, ".exe": true, ".dmg": true, ".pkg": true,
	".deb": true, ".rpm": true, ".apk": true,
	// Disk images & binaries
	".iso": true, ".img": true, ".bin": true,
	".dll": true, ".so": true, ".dylib": true, ".wasm": true,
	// Images
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".svg": true, ".ico": true, ".webp": true,
	// Media
	".mp3": true, ".mp4": true, ".avi": true, ".mov": true,
	".webm": true, ".ogg": true, ".wav": true,
	// Documents (non-text)
	".pdf": true, ".doc": true, ".docx": true, ".xls": true,
	".xlsx": true, ".ppt": true, ".pptx": true,
	// Fonts
	".woff": true, ".woff2": true, ".ttf": true, ".otf": true,
	// Data
	".sqlite": true, ".db": true,
}

// isCrawlablePath returns false for URL paths ending in a binary/download extension.
func isCrawlablePath(path string) bool {
	lower := strings.ToLower(path)
	// Check compound extensions first (.tar.gz, .tar.bz2, .tar.xz)
	for _, compound := range []string{".tar.gz", ".tar.bz2", ".tar.xz"} {
		if strings.HasSuffix(lower, compound) {
			return false
		}
	}
	// Check single extension
	ext := filepath.Ext(lower)
	return !skipExtensions[ext]
}

func DiscoverLinks(sourceID, host string, links []string, currentDepth, maxDepth int, exclusions []string) []PageDTO {
	if currentDepth >= maxDepth {
		return nil
	}

	var newPages []PageDTO
	seen := make(map[string]bool)

	for _, link := range links {
		// 1. External Check
		linkU, err := url.Parse(link)
		if err != nil || linkU.Host != host {
			continue
		}

		// Scheme Check
		if linkU.Scheme != "http" && linkU.Scheme != "https" {
			continue
		}

		// Binary Extension Check
		if !isCrawlablePath(linkU.Path) {
			continue
		}

		// Normalize: Strip Fragment
		linkU.Fragment = ""
		normalizedLink := linkU.String()

		// 2. Exclusion Check
		excluded := false
		for _, ex := range exclusions {
			if matched, _ := regexp.MatchString(ex, normalizedLink); matched {
				excluded = true
				break
			}
		}
		if excluded {
			continue
		}

		if seen[normalizedLink] {
			continue
		}
		seen[normalizedLink] = true

		newPages = append(newPages, PageDTO{
			SourceID: sourceID,
			URL:      normalizedLink,
			Status:   "pending",
			Depth:    currentDepth + 1,
		})
	}
	return newPages
}
