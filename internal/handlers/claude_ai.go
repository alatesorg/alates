package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"alates/internal/auth"
	"alates/internal/models"
)

const defaultClaudeEndpoint = "https://api.anthropic.com/v1/messages"
const defaultClaudeModel = "claude-sonnet-4-20250514"

type claudeDesignPayload struct {
	Title         string         `json:"title"`
	Excerpt       string         `json:"excerpt"`
	SEOTitle      string         `json:"seo_title"`
	SEODesc       string         `json:"seo_description"`
	EnablePlugins []string       `json:"enable_plugins,omitempty"`
	CustomCSS     string         `json:"custom_css,omitempty"`
	Blocks        []models.Block `json:"blocks"`
}

func (s *Server) getClaudeEndpoint() string {
	if opt, ok, err := s.Store.GetOption("claude_endpoint_override"); err == nil && ok && strings.TrimSpace(opt) != "" {
		return strings.TrimSpace(opt)
	}
	return defaultClaudeEndpoint
}

func (s *Server) resolveClaudeKeyAndModel() (apiKey string, model string, hasSavedKey bool, hasEnvKey bool) {
	if savedKey, ok, err := s.Store.GetOption("claude_api_key"); err == nil && ok && strings.TrimSpace(savedKey) != "" {
		apiKey = strings.TrimSpace(savedKey)
		hasSavedKey = true
	}
	if envKey := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")); envKey != "" {
		hasEnvKey = true
		if apiKey == "" {
			apiKey = envKey
		}
	}
	model = defaultClaudeModel
	if savedModel, ok, err := s.Store.GetOption("claude_model"); err == nil && ok && strings.TrimSpace(savedModel) != "" {
		model = strings.TrimSpace(savedModel)
	}
	return apiKey, model, hasSavedKey, hasEnvKey
}

func (s *Server) handleAPIClaudeConfigGet(w http.ResponseWriter, r *http.Request) {
	states, _ := s.Store.GetActivePlugins()
	key, model, hasSaved, hasEnv := s.resolveClaudeKeyAndModel()
	mcpToken, _ := s.ensureMCPToken()
	writeJSON(w, http.StatusOK, map[string]any{
		"plugin_active": states["claude-ai"],
		"configured":    key != "",
		"has_saved_key": hasSaved,
		"has_env_key":   hasEnv,
		"model":         model,
		"mcp_token":     mcpToken,
	})
}

func (s *Server) handleAPIClaudeConfigSave(w http.ResponseWriter, r *http.Request) {
	var body struct {
		APIKey   string `json:"api_key"`
		Model    string `json:"model"`
		ClearKey bool   `json:"clear_key"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if body.ClearKey {
		if err := s.Store.SetOption("claude_api_key", ""); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else if k := strings.TrimSpace(body.APIKey); k != "" {
		if err := s.Store.SetOption("claude_api_key", k); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	m := strings.TrimSpace(body.Model)
	if m == "" {
		m = defaultClaudeModel
	}
	if err := s.Store.SetOption("claude_model", m); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.handleAPIClaudeConfigGet(w, r)
}

func buildClaudeSayapPrompt(userIdea string) string {
	return fmt.Sprintf(`Act as Claude Studio AI inside Alates CMS (Sayap Page Builder + 12 Native Plugins).
Return ONLY a single valid JSON object (no markdown commentary outside JSON) implementing this request:
%q

Available Alates plugin slugs you can include in "enable_plugins":
claude-ai, sayap, seo-sitemap, rss-feed, social-share, table-of-contents, code-highlight, contact-form, reading-time, custom-css, security-headers, maintenance-mode

JSON schema:
{
  "title": "Concise page or article title",
  "excerpt": "Short 1-sentence summary",
  "seo_title": "SEO meta title",
  "seo_description": "SEO meta description (under 155 chars)",
  "enable_plugins": ["claude-ai", "sayap", "seo-sitemap", "rss-feed", "social-share", "table-of-contents", "code-highlight", "contact-form", "reading-time", "custom-css", "security-headers"],
  "custom_css": "",
  "blocks": [
    {
      "id": "blk_hero_1",
      "type": "hero",
      "props": {
        "badge": "SHORT UPPERCASE BADGE",
        "title": "Main Headline",
        "subtitle": "Compelling 1-2 sentence subtitle",
        "buttonText": "Primary CTA",
        "buttonUrl": "#contact",
        "secText": "Secondary CTA",
        "secUrl": "#features",
        "align": "left",
        "bgColor": "#0f172a",
        "textColor": "#ffffff"
      }
    },
    {
      "id": "blk_cards_1",
      "type": "cards",
      "props": {
        "heading": "Key Highlights",
        "items": [
          {"icon": "01", "title": "Feature One", "desc": "Clear benefit statement."},
          {"icon": "02", "title": "Feature Two", "desc": "Clear benefit statement."},
          {"icon": "03", "title": "Feature Three", "desc": "Clear benefit statement."}
        ]
      }
    },
    {
      "id": "blk_para_1",
      "type": "paragraph",
      "props": {
        "html": "<p>Rich editorial copy with <strong>emphasis</strong> matching the user's language.</p>",
        "align": "left"
      }
    },
    {
      "id": "blk_quote_1",
      "type": "quote",
      "props": {
        "text": "Customer testimonial or brand statement.",
        "author": "Founder Name"
      }
    },
    {
      "id": "blk_form_1",
      "type": "contact_form",
      "props": {
        "heading": "Get in Touch",
        "submitText": "Send Message"
      }
    }
  ]
}`, userIdea)
}

func extractJSONObject(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	if start := strings.Index(s, "{"); start >= 0 {
		if end := strings.LastIndex(s, "}"); end > start {
			s = s[start : end+1]
		}
	}
	if !json.Valid([]byte(s)) {
		return nil, fmt.Errorf("response does not contain valid JSON object")
	}
	return []byte(s), nil
}

func normalizeGeneratedBlocks(blocks []models.Block) []models.Block {
	for i := range blocks {
		if strings.TrimSpace(blocks[i].ID) == "" {
			blocks[i].ID = fmt.Sprintf("blk_ai_%d", i+1)
		}
		if blocks[i].Props == nil {
			blocks[i].Props = map[string]any{}
		}
		if blocks[i].Styles == nil {
			blocks[i].Styles = map[string]string{}
		}
	}
	return blocks
}

func (s *Server) saveGeneratedDesign(r *http.Request, parsed claudeDesignPayload, targetType, status string) (*models.ContentItem, error) {
	if targetType != "post" {
		targetType = "page"
	}
	if status != "published" {
		status = "draft"
	}
	u, _ := auth.UserFromContext(r.Context())
	var authorID int64 = 1
	if u != nil && u.ID > 0 {
		authorID = u.ID
	}
	title := strings.TrimSpace(parsed.Title)
	if title == "" {
		title = "AI Designed Page"
	}
	blocks := normalizeGeneratedBlocks(parsed.Blocks)
	bJSON, _ := json.Marshal(blocks)

	item := &models.ContentItem{
		Type:       targetType,
		Status:     status,
		Title:      title,
		Excerpt:    strings.TrimSpace(parsed.Excerpt),
		BlocksJSON: string(bJSON),
		Blocks:     blocks,
		AuthorID:   authorID,
		SEOTitle:   strings.TrimSpace(parsed.SEOTitle),
		SEODesc:    strings.TrimSpace(parsed.SEODesc),
	}
	saved, err := s.Store.SaveContent(item)
	if err != nil {
		return nil, err
	}
	if len(parsed.EnablePlugins) > 0 {
		states, _ := s.Store.GetActivePlugins()
		for _, slug := range parsed.EnablePlugins {
			slug = strings.TrimSpace(slug)
			if slug != "" {
				states[slug] = true
			}
		}
		_ = s.Store.SaveActivePlugins(states)
	}
	if css := strings.TrimSpace(strings.ReplaceAll(parsed.CustomCSS, "</style", "")); css != "" {
		settings, err := s.Store.GetSettings()
		if err == nil {
			settings.CustomCSS = css
			_ = s.Store.SaveSettings(settings)
		}
	}
	return saved, nil
}

func (s *Server) handleAPIClaudeDesign(w http.ResponseWriter, r *http.Request) {
	states, _ := s.Store.GetActivePlugins()
	if !states["claude-ai"] {
		writeJSONError(w, http.StatusForbidden, "Claude AI Designer plugin is inactive. Enable it in Plugins first.")
		return
	}

	var body struct {
		Prompt     string `json:"prompt"`
		TargetType string `json:"target_type"` // "page" or "post"
		Status     string `json:"status"`      // "draft" or "published"
		Model      string `json:"model"`
		APIKey     string `json:"api_key"`
		Save       bool   `json:"save"`
		PromptOnly bool   `json:"prompt_only"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	prompt := strings.TrimSpace(body.Prompt)
	if prompt == "" {
		writeJSONError(w, http.StatusBadRequest, "Prompt is required")
		return
	}
	if body.PromptOnly {
		writeJSON(w, http.StatusOK, map[string]any{
			"copy_prompt": buildClaudeSayapPrompt(prompt),
		})
		return
	}

	if inline := strings.TrimSpace(body.APIKey); inline != "" {
		_ = s.Store.SetOption("claude_api_key", inline)
	}
	apiKey, savedModel, _, _ := s.resolveClaudeKeyAndModel()
	if strings.TrimSpace(body.Model) != "" {
		savedModel = strings.TrimSpace(body.Model)
	}
	if apiKey == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"needs_key":   true,
			"copy_prompt": buildClaudeSayapPrompt(prompt),
		})
		return
	}

	reqBody := map[string]any{
		"model":      savedModel,
		"max_tokens": 3000,
		"system":     "You output strict JSON for Alates Sayap CMS blocks matching the schema requested by the user.",
		"messages": []map[string]string{
			{"role": "user", "content": buildClaudeSayapPrompt(prompt)},
		},
	}
	rawReq, _ := json.Marshal(reqBody)

	httpClient := &http.Client{Timeout: 55 * time.Second}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.getClaudeEndpoint(), bytes.NewReader(rawReq))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := httpClient.Do(req)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Failed to contact Claude API: "+err.Error())
		return
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))

	var claudeResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(respBytes, &claudeResp)
	if resp.StatusCode >= 400 {
		msg := fmt.Sprintf("Claude API returned HTTP %d", resp.StatusCode)
		if claudeResp.Error != nil && claudeResp.Error.Message != "" {
			msg = "Claude API error: " + claudeResp.Error.Message
		}
		writeJSONError(w, http.StatusBadGateway, msg)
		return
	}

	var combined strings.Builder
	for _, c := range claudeResp.Content {
		if c.Type == "text" {
			combined.WriteString(c.Text)
		}
	}
	jsonBytes, err := extractJSONObject(combined.String())
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Claude output did not contain valid JSON design: "+err.Error())
		return
	}

	var parsed claudeDesignPayload
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil || len(parsed.Blocks) == 0 {
		writeJSONError(w, http.StatusBadGateway, "Claude JSON did not contain valid Sayap blocks")
		return
	}
	parsed.Blocks = normalizeGeneratedBlocks(parsed.Blocks)

	if body.Save {
		saved, err := s.saveGeneratedDesign(r, parsed, body.TargetType, body.Status)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"saved":  true,
			"item":   saved,
			"design": parsed,
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"saved":  false,
		"design": parsed,
	})
}

func (s *Server) handleAPIClaudeApplyJSON(w http.ResponseWriter, r *http.Request) {
	states, _ := s.Store.GetActivePlugins()
	if !states["claude-ai"] {
		writeJSONError(w, http.StatusForbidden, "Claude AI Designer plugin is inactive. Enable it in Plugins first.")
		return
	}
	var body struct {
		RawJSON    string `json:"raw_json"`
		TargetType string `json:"target_type"`
		Status     string `json:"status"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}
	jsonBytes, err := extractJSONObject(body.RawJSON)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Could not find valid JSON design object: "+err.Error())
		return
	}
	var parsed claudeDesignPayload
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil || len(parsed.Blocks) == 0 {
		writeJSONError(w, http.StatusBadRequest, "Design JSON must include at least one block in \"blocks\"")
		return
	}
	parsed.Blocks = normalizeGeneratedBlocks(parsed.Blocks)
	saved, err := s.saveGeneratedDesign(r, parsed, body.TargetType, body.Status)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"saved":  true,
		"item":   saved,
		"design": parsed,
	})
}
