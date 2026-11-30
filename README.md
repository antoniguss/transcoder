# Transcoder: Distributed Media Transcoding and Streaming

> [!WARNING]
> I'm developing this to learn, this is a work in progress. Some features are only planned or partially implemented and they can change. 

[![Go](https://github.com/antoniguss/transcoder/actions/workflows/go.yml/badge.svg)](https://github.com/antoniguss/transcoder/actions/workflows/go.yml)

A video transcoding service written in Go. Accepts media uploads, transcodes using FFmpeg and serves media for adaptive-bitrate HLS streaming. 

The goal is to report job progress, monitor service health, perform tasks in a distributed, failure transparent manner, and achieve a robust, observable system.

- **Built with:** Go, Docker, FFmpeg, HLS
- **Planning to use:** message queues, object storage (S3/MiniIO), Prometheus, Grafana, OpenTelemetry

## Quickstart
Requires Docker, or Go 1.27+ with 'ffmpeg' installed and on the `PATH`. 

```bash
# 1. clone the respository
git clone https://github.com/antoniguss/transcoder
cd transcoder

# 2. Start the server using Docker...
docker compose -f deploy/compose.yaml up --build -d
# 2a. or simply using go
go run ./cmd/server 

# 3. Upload a file to start a job
curl -F file=@nature.mp4 localhost:8080/upload
# → {"id": "abc123"}

# 4. Check job status
curl localhost:8080/jobs/abc123                               
# → {"state": "transcoding", "progress": 0.21}

# 3. Stream once done
ffplay http://localhost:8080/jobs/abc123/hls/master.m3u8
```

See [Configuration](#configuration) for server options


## Configuration
Server arguments:
```bash
-addr string
    address to listen on (default ":8080")
-data-dir string
    directory for uploads and outputs (default "data")
-workers int
    number of workers to handle transcoding jobs (default 5)
```
