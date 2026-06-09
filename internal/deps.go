//go:build deps

package internal

// This file ensures all required dependencies are tracked in go.mod
// even before they are used in actual code. Remove individual imports
// as they are referenced in real code.

import (
	_ "github.com/cloudwego/eino"
	_ "github.com/cloudwego/eino-ext/components/model/openai"
	_ "github.com/google/uuid"
	_ "github.com/gorilla/websocket"
	_ "github.com/mattn/go-sqlite3"
	_ "github.com/redis/go-redis/v9"
)
