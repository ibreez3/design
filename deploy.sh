#!/bin/bash

PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
SERVER_DIR="$PROJECT_DIR/server"
WEB_DIR="$PROJECT_DIR/web"
BINARY="$PROJECT_DIR/design-server"
PID_FILE="$PROJECT_DIR/.server.pid"
LOG_FILE="$PROJECT_DIR/server.log"

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

info()  { echo -e "${GREEN}[INFO]${NC} $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
err()   { echo -e "${RED}[ERROR]${NC} $*"; exit 1; }

build_backend() {
    info "Building Go backend..."
    cd "$SERVER_DIR"
    GOPROXY=https://goproxy.cn go build -o "$BINARY" ./cmd/server/ || err "Go build failed"
    info "Backend built: $BINARY"
}

build_frontend() {
    info "Building React frontend..."
    cd "$WEB_DIR"
    npm run build 2>&1 | tail -3
    info "Frontend built: $WEB_DIR/dist/"
}

stop_server() {
    if [ -f "$PID_FILE" ]; then
        pid=$(cat "$PID_FILE")
        if kill -0 "$pid" 2>/dev/null; then
            info "Stopping server (PID: $pid)..."
            kill "$pid" 2>/dev/null
            sleep 1
            kill -0 "$pid" 2>/dev/null && kill -9 "$pid" 2>/dev/null
            info "Server stopped."
        else
            warn "PID $pid not running, cleaning up."
        fi
        rm -f "$PID_FILE"
        return 0
    fi
    pid=$(pgrep -f "$BINARY" 2>/dev/null || true)
    if [ -n "$pid" ]; then
        info "Stopping server (PID: $pid)..."
        kill "$pid" 2>/dev/null
        sleep 1
        info "Server stopped."
    fi
}

start_server() {
    info "Starting server..."
    cd "$SERVER_DIR"
    nohup "$BINARY" >> "$LOG_FILE" 2>&1 &
    pid=$!
    echo "$pid" > "$PID_FILE"
    sleep 2
    if kill -0 "$pid" 2>/dev/null; then
        info "Server started (PID: $pid)"
        info "  API:  http://localhost:8080/api/v1"
        info "  Log:  tail -f $LOG_FILE"
    else
        cat "$LOG_FILE" | tail -10
        err "Server failed to start. See log above."
    fi
}

show_status() {
    if [ -f "$PID_FILE" ]; then
        pid=$(cat "$PID_FILE")
        if kill -0 "$pid" 2>/dev/null; then
            info "Server running (PID: $pid)"
            echo "  API: http://localhost:8080/api/v1"
            return 0
        fi
    fi
    warn "Server not running."
    return 1
}

case "${1:-}" in
    --update|-u)
        info "=== Update Backend ==="
        stop_server
        build_backend
        start_server
        ;;
    --stop|-s)
        stop_server
        ;;
    --restart|-r)
        stop_server
        start_server
        ;;
    --status)
        show_status
        ;;
    --logs|-l)
        [ -f "$LOG_FILE" ] && tail -f "$LOG_FILE" || warn "No log file."
        ;;
    --build|-b)
        build_backend
        build_frontend
        ;;
    --dev)
        info "=== Dev Mode ==="
        build_backend
        start_server
        info "Starting frontend dev server..."
        cd "$WEB_DIR" && npm run dev &
        echo ""
        info "Backend:  http://localhost:8080"
        info "Frontend: http://localhost:5173"
        info "Ctrl+C to stop all."
        wait
        ;;
    *)
        info "=== Deploy ==="
        build_backend
        build_frontend
        stop_server
        start_server
        ;;
esac
