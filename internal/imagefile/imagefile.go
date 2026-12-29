// Package imagefile finds, loads and saves image files.
package imagefile

import (
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxImageFileBytes = 64 * 1024 * 1024
	maxImageDimension = 8192
	maxDecodedPixels  = 32 * 1024 * 1024
)

// Load loads an image file from the filesystem and decodes it into an image.Image.
// It supports JPEG (.jpg, .jpeg) and PNG (.png) image formats. The function automatically
// detects the image format based on the file extension and uses the appropriate decoder.
//
// Parameters:
//   - filename: Path to the image file to load
//
// Returns the decoded image and an error if the file cannot be opened, the format is
// unsupported, or decoding fails.
//
// Supported formats:
//   - JPEG: .jpg, .jpeg extensions
//   - PNG: .png extension
//
// Example:
//
//	img, err := Load("photo.jpg")
//	if err != nil {
//	    log.Fatal(err)
//	}
func Load(filename string) (img image.Image, err error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}
	defer func() {
		err = errors.Join(err, file.Close())
	}()
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("error stating file: %w", err)
	}
	if info.Size() > maxImageFileBytes {
		return nil, fmt.Errorf("image file is %d bytes, maximum is %d", info.Size(), maxImageFileBytes)
	}

	// Get the file extension
	ext := strings.ToLower(filepath.Ext(filename))

	var cfg image.Config
	switch ext {
	case ".jpg", ".jpeg":
		cfg, err = jpeg.DecodeConfig(file)
	case ".png":
		cfg, err = png.DecodeConfig(file)
	default:
		return nil, fmt.Errorf("unsupported image format: %s", ext)
	}
	if err != nil {
		return nil, fmt.Errorf("error decoding image configuration: %w", err)
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxImageDimension || cfg.Height > maxImageDimension || cfg.Width > maxDecodedPixels/cfg.Height {
		return nil, fmt.Errorf("image dimensions %dx%d exceed decoding limits", cfg.Width, cfg.Height)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("error rewinding image: %w", err)
	}

	switch ext {
	case ".jpg", ".jpeg":
		img, err = jpeg.Decode(file)
	case ".png":
		img, err = png.Decode(file)
	}
	if err != nil {
		return nil, fmt.Errorf("error decoding image: %w", err)
	}

	return img, nil
}

// Save encodes and saves an image to the provided writer in PNG format.
// The function uses PNG encoding to preserve image quality and transparency information.
//
// Parameters:
//   - img: The image to be encoded and saved
//   - w: The writer where the encoded PNG data will be written
//
// Returns an error if the PNG encoding fails or writing to the destination fails.
//
// Example:
//
//	file, err := os.Create("output.png")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer file.Close()
//	err = Save(img, file)
func Save(img image.Image, w io.Writer) error {
	return png.Encode(w, img)
}

// List recursively scans a directory and returns a slice of paths to all image files found.
// It walks through the entire directory tree and identifies image files based on their extensions.
// Only files with supported image extensions are included in the results.
//
// Parameters:
//   - dir: The root directory path to scan for image files
//
// Returns a slice of file paths to all discovered image files and an error if the directory
// cannot be accessed or traversed.
//
// Supported image extensions:
//   - .jpg, .jpeg (JPEG format)
//   - .png (PNG format)
//
// Example:
//
//	imageFiles, err := List("./photos")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Found %d image files\n", len(imageFiles))
func List(dir string) ([]string, error) {
	var images []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && isImageFile(path) {
			images = append(images, path)
		}
		return nil
	})
	return images, err
}

func isImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png"
}
