package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"alates/internal/models"
)

type mcpRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params"`
}

func (s *Server) ensureMCPToken() (string, error) {
	if tok, ok, err := s.Store.GetOption("mcp_token"); err == nil && ok && strings.TrimSpace(tok) != "" {
		return strings.TrimSpace(tok), nil
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	tok := "alates_mcp_" + hex.EncodeToString(b)
	if err := s.Store.SetOption("mcp_token", tok); err != nil {
		return "", err
	}
	return tok, nil
}

func (s *Server) isMCPAuthorized(r *http.Request) bool {
	if s.currentUser(r) != nil {
		return true
	}
	authHdr := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHdr), "bearer ") {
		tok := strings.TrimSpace(authHdr[7:])
		expected, err := s.ensureMCPToken()
		if err == nil && expected != "" && tok == expected {
			return true
		}
	}
	return false
}

func writeMCPResult(w http.ResponseWriter, id any, result any) {
	writeJSON(w, http.StatusOK, map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	})
}

func writeMCPError(w http.ResponseWriter, status int, id any, code int, msg string) {
	writeJSON(w, status, map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]any{
			"code":    code,
			"message": msg,
		},
	})
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	if !s.isMCPAuthorized(r) {
		writeMCPError(w, http.StatusUnauthorized, nil, -32001, "Unauthorized: provide valid Bearer mcp_token")
		return
	}

	var req mcpRequest
	if err := decodeJSON(r, &req); err != nil {
		writeMCPError(w, http.StatusBadRequest, nil, -32700, "Parse error")
		return
	}

	switch req.Method {
	case "initialize":
		writeMCPResult(w, req.ID, map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]any{
				"tools": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    "alates-cms-mcp",
				"version": "1.0.0",
			},
		})
	case "notifications/initialized":
		writeMCPResult(w, req.ID, map[string]any{})
	case "tools/list":
		writeMCPResult(w, req.ID, map[string]any{
			"tools": []map[string]any{
				{
					"name":        "alates_list_plugins",
					"description": "List all 12 built-in free Alates CMS plugins and their current activation state.",
					"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
				},
				{
					"name":        "alates_toggle_plugin",
					"description": "Enable or disable an Alates plugin by slug (claude-ai, sayap, seo-sitemap, rss-feed, social-share, table-of-contents, code-highlight, contact-form, reading-time, custom-css, security-headers, maintenance-mode).",
					"inputSchema": map[string]any{
						"type":     "object",
						"required": []string{"slug", "active"},
						"properties": map[string]any{
							"slug":   map[string]any{"type": "string"},
							"active": map[string]any{"type": "boolean"},
						},
					},
				},
				{
					"name":        "alates_create_page",
					"description": "Create and publish a visual Sayap page or blog post in Alates CMS.",
					"inputSchema": map[string]any{
						"type":     "object",
						"required": []string{"title", "blocks"},
						"properties": map[string]any{
							"title":       map[string]any{"type": "string"},
							"target_type": map[string]any{"type": "string", "enum": []string{"page", "post"}},
							"status":      map[string]any{"type": "string", "enum": []string{"published", "draft"}},
							"blocks":      map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
						},
					},
				},
				{
					"name":        "alates_list_contents",
					"description": "List published and draft pages and posts stored in Alates CMS.",
					"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
				},
				{
					"name":        "alates_set_custom_css",
					"description": "Apply live theme stylesheet CSS via Palette Custom CSS plugin.",
					"inputSchema": map[string]any{
						"type":     "object",
						"required": []string{"css"},
						"properties": map[string]any{
							"css": map[string]any{"type": "string"},
						},
					},
				},
			},
		})
	case "tools/call":
		name, _ := req.Params["name"].(string)
		args, _ := req.Params["arguments"].(map[string]any)
		textOut, err := s.executeMCPTool(name, args)
		if err != nil {
			writeMCPResult(w, req.ID, map[string]any{
				"isError": true,
				"content": []map[string]string{{"type": "text", "text": err.Error()}},
			})
			return
		}
		writeMCPResult(w, req.ID, map[string]any{
			"content": []map[string]string{{"type": "text", "text": textOut}},
		})
	default:
		writeMCPError(w, http.StatusOK, req.ID, -32601, "Method not found: "+req.Method)
	}
}

func (s *Server) executeMCPTool(name string, args map[string]any) (string, error) {
	switch name {
	case "alates_list_plugins":
		states, err := s.Store.GetActivePlugins()
		if err != nil {
			return "", err
		}
		b, _ := json.MarshalIndent(s.Plugins.List(states), "", "  ")
		return string(b), nil

	case "alates_toggle_plugin":
		slug, _ := args["slug"].(string)
		active, _ := args["active"].(bool)
		if strings.TrimSpace(slug) == "" {
			return "", fmt.Errorf("slug is required")
		}
		states, _ := s.Store.GetActivePlugins()
		states[strings.TrimSpace(slug)] = active
		if err := s.Store.SaveActivePlugins(states); err != nil {
			return "", err
		}
		b, _ := json.MarshalIndent(s.Plugins.List(states), "", "  ")
		return string(b), nil

	case "alates_create_page":
		title, _ := args["title"].(string)
		targetType, _ := args["target_type"].(string)
		status, _ := args["status"].(string)
		if targetType != "post" {
			targetType = "page"
		}
		if status != "draft" {
			status = "published"
		}
		rawBlocks, _ := json.Marshal(args["blocks"])
		var blocks []models.Block
		if err := json.Unmarshal(rawBlocks, &blocks); err != nil || len(blocks) == 0 {
			return "", fmt.Errorf("blocks must be a non-empty array of Sayap blocks")
		}
		blocks = normalizeGeneratedBlocks(blocks)
		bJSON, _ := json.Marshal(blocks)
		saved, err := s.Store.SaveContent(&models.ContentItem{
			Type:       targetType,
			Status:     status,
			Title:      strings.TrimSpace(title),
			BlocksJSON: string(bJSON),
			Blocks:     blocks,
			AuthorID:   1,
		})
		if err != nil {
			return "", err
		}
		out, _ := json.MarshalIndent(saved, "", "  ")
		return string(out), nil

	case "alates_list_contents":
		items, err := s.Store.ListContents("", "", "", 50)
		if err != nil {
			return "", err
		}
		b, _ := json.MarshalIndent(items, "", "  ")
		return string(b), nil

	case "alates_set_custom_css":
		css, _ := args["css"].(string)
		settings, err := s.Store.GetSettings()
		if err != nil {
			return "", err
		}
		settings.CustomCSS = strings.ReplaceAll(css, "</style", "")
		if err := s.Store.SaveSettings(settings); err != nil {
			return "", err
		}
		return "Custom CSS updated cleanly.", nil

	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
}
