# Stupid Image Sorter

A small command-line tool that organizes photos and videos into folders by year.

The sorter recursively scans a source directory, reads each file's creation date,
and copies or moves supported media into:

```text
<destination>/<year>/<original filename>
```

For example, `holiday.jpg` is placed in `2024/holiday.jpg` when its captured or
recorded date is in 2024.

## Features

- Recursively scans source directories
- Reads photo and video metadata dates
- Falls back to the file modification time
- Organizes media into year-based folders
- Supports copy and move modes
- Offers a dry run with no filesystem changes
- Adds a numeric suffix when a destination filename already exists
- Skips symlinks and unsupported file types
- Prevents the destination from being the source or inside the source

## Supported formats

**Images:** `.jpg`, `.jpeg`, `.png`, `.gif`, `.webp`, `.tif`, `.tiff`, `.heic`,
`.heif`, `.avif`, `.jxl`, `.dng`, `.cr2`, `.cr3`, `.nef`, `.arw`, `.orf`, `.rw2`,
and `.raf`

**Videos:** `.mp4`, `.mov`, `.m4v`, `.mts`, `.m2ts`, `.mkv`, `.webm`, `.avi`,
`.wmv`, `.flv`, `.mpg`, `.mpeg`, `.3gp`, and `.ts`

File extensions are matched case-insensitively.

## Requirements

- Go 1.18 or newer

## Build

```bash
go build -o image-sorter .
```

## Usage

Copy media without removing anything from the source:

```bash
./image-sorter -source /data/photos -destination /data/organised
```

Preview the operation:

```bash
./image-sorter -source /data/photos -destination /data/organised -dry-run
```

Move media instead of copying it:

```bash
./image-sorter -source /data/photos -destination /data/organised -move
```

Run it directly with Go:

```bash
go run . -source /data/photos -destination /data/organised
```

## Options

| Option | Default | Description |
| --- | --- | --- |
| `-source` | `/data/photos` | Directory to scan recursively |
| `-destination` | `/data/organised` | Directory where year folders are created |
| `-dry-run` | `false` | Print planned actions without changing files |
| `-move` | `false` | Move files instead of copying them |

## Date selection

For images, the tool reads the media metadata's capture time.

For videos, it checks the video creation date and then the movie creation date.

If metadata cannot be read or no date is available, the tool uses the file's
modification time. The resulting year is used as the destination folder name.

## Duplicate filenames

Existing destination files are never overwritten. A duplicate is renamed with a
numeric suffix:

```text
photo.jpg
photo_1.jpg
photo_2.jpg
```
