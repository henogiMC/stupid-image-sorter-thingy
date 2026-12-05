
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	mediameta "github.com/0x20h/go-media-metadata"
)

var imageExtensions = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true,
	".gif": true, ".webp": true, ".tif": true,
	".tiff": true, ".heic": true, ".heif": true,
	".avif": true, ".jxl": true, ".dng": true,
	".cr2": true, ".cr3": true, ".nef": true,
	".arw": true, ".orf": true, ".rw2": true,
	".raf": true,
}

var videoExtensions = map[string]bool{
	".mp4": true, ".mov": true, ".m4v": true,
	".mts": true, ".m2ts": true, ".mkv": true,
	".webm": true, ".avi": true, ".wmv": true,
	".flv": true, ".mpg": true, ".mpeg": true,
	".3gp": true, ".ts": true,
}

func getDate(path string, isVideo bool, modTime time.Time) time.Time {
	file, err := os.Open(path)
	if err != nil {
		return modTime
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return modTime
	}

	if isVideo {
		video, err := mediameta.ReadVideo(file, info.Size())

		if err == nil {
			if !video.Created.IsZero() {
				return video.Created
			}

			if !video.MovieCreated.IsZero() {
				return video.MovieCreated
			}
		}
	} else {
		metadata, err := mediameta.ReadAll(file, info.Size())

		if err == nil && !metadata.Taken.Time.IsZero() {
			return metadata.Taken.Time
		}
	}

	return modTime
}

func uniquePath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}

	dir := filepath.Dir(path)
	ext := filepath.Ext(path)
	name := strings.TrimSuffix(filepath.Base(path), ext)

	for i := 1; ; i++ {
		candidate := filepath.Join(
			dir,
			fmt.Sprintf("%s_%d%s", name, i, ext),
		)

		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

func copyFile(src, dst string, info os.FileInfo) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(
		dst,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		info.Mode().Perm(),
	)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()

	if copyErr != nil {
		os.Remove(dst)
		return copyErr
	}

	if closeErr != nil {
		os.Remove(dst)
		return closeErr
	}

	os.Chtimes(dst, info.ModTime(), info.ModTime())

	return nil
}

func main() {
	source := flag.String("source", "/data/photos", "Source directory")
	destination := flag.String("destination", "/data/organised", "Destination directory")
	dryRun := flag.Bool("dry-run", false, "Only show what would happen")
	move := flag.Bool("move", false, "Move instead of copy")

	flag.Parse()

	src, err := filepath.Abs(*source)
	if err != nil {
		fmt.Println("Invalid source:", err)
		os.Exit(1)
	}

	dst, err := filepath.Abs(*destination)
	if err != nil {
		fmt.Println("Invalid destination:", err)
		os.Exit(1)
	}

	src, err = filepath.EvalSymlinks(src)
	if err != nil {
		fmt.Println("Source error:", err)
		os.Exit(1)
	}

	if src == dst || strings.HasPrefix(dst, src+string(os.PathSeparator)) {
		fmt.Println("Destination must be outside source directory.")
		os.Exit(1)
	}

	if _, err := os.Stat(src); err != nil {
		fmt.Println("Source does not exist:", err)
		os.Exit(1)
	}

	if !*dryRun {
		if err := os.MkdirAll(dst, 0755); err != nil {
			fmt.Println("Destination error:", err)
			os.Exit(1)
		}
	}

	var copied, skipped, failed int

	fmt.Println("Source:", src)
	fmt.Println("Destination:", dst)
	fmt.Println("----------------------------------")

	err = filepath.WalkDir(src, func(
		path string,
		entry os.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			fmt.Println("ERROR:", path, walkErr)
			failed++
			return nil
		}

		if entry.IsDir() {
			if path == dst {
				return filepath.SkipDir
			}
			return nil
		}

		if entry.Type()&os.ModeSymlink != 0 || !entry.Type().IsRegular() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))

		isImage := imageExtensions[ext]
		isVideo := videoExtensions[ext]

		if !isImage && !isVideo {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			failed++
			fmt.Println("ERROR:", path, err)
			return nil
		}

		date := getDate(path, isVideo, info.ModTime())
		year := date.Format("2006")

		yearDir := filepath.Join(dst, year)
		target := uniquePath(filepath.Join(yearDir, entry.Name()))

		action := "COPY"
		if *move {
			action = "MOVE"
		}

		fmt.Printf("[%s] %s -> %s\n", action, path, target)

		if *dryRun {
			copied++
			return nil
		}

		if err := os.MkdirAll(yearDir, 0755); err != nil {
			failed++
			fmt.Println("ERROR:", err)
			return nil
		}

		if *move {
			err = os.Rename(path, target)
		} else {
			err = copyFile(path, target, info)
		}

		if err != nil {
			failed++
			fmt.Println("ERROR:", err)
			return nil
		}

		copied++
		return nil
	})

	if err != nil {
		fmt.Println("Scan error:", err)
		os.Exit(1)
	}

	fmt.Println("----------------------------------")
	fmt.Println("Finished!")
	fmt.Println("Processed:", copied)
	fmt.Println("Skipped:", skipped)
	fmt.Println("Failed:", failed)

	if *dryRun {
		fmt.Println("DRY RUN - No files were changed.")
	}
}
