package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// APIError is an error answer of the game server.
type APIError struct {
	Status  int
	Code    string
	Message string
	Details []OrderIssue
}

// OrderIssue is one rejected order line.
type OrderIssue struct {
	Noble   string `json:"noble"`
	Line    int    `json:"line"`
	Source  string `json:"source"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Message)
}

// gameClient is the REST client of one account on one server.
type gameClient struct {
	base   string
	http   *http.Client
	tokens *tokenSource

	versionMu sync.Mutex
	version   string
}

func newGameClient(base string, tokens *tokenSource) *gameClient {
	return &gameClient{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 60 * time.Second}, tokens: tokens}
}

func (c *gameClient) do(ctx context.Context, method, path string, body any, out any) error {
	// The server refuses the writes of a client that does not declare its build:
	// the bots run the server's own version.
	version := ""
	if method != http.MethodGet {
		var err error
		if version, err = c.serverVersion(ctx); err != nil {
			return err
		}
	}
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	refreshed := false
	for attempt := 0; ; attempt++ {
		token, err := c.tokens.Token(ctx)
		if err != nil {
			return err
		}
		request, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		request.Header.Set("Authorization", "Bearer "+token)
		if payload != nil {
			request.Header.Set("Content-Type", "application/json")
		}
		if version != "" {
			request.Header.Set("X-Client-Version", version)
		}
		response, err := c.http.Do(request)
		if err == nil {
			raw, _ := io.ReadAll(response.Body)
			response.Body.Close()
			switch {
			case response.StatusCode == http.StatusUnauthorized && !refreshed:
				refreshed = true
				if _, refreshErr := c.tokens.Invalidate(ctx); refreshErr != nil {
					return refreshErr
				}
				continue
			case response.StatusCode >= 500 && attempt < 3:
				// retry below
			case response.StatusCode >= 300:
				return decodeAPIError(response.StatusCode, raw)
			default:
				if out == nil || len(bytes.TrimSpace(raw)) == 0 {
					return nil
				}
				if text, ok := out.(*string); ok {
					*text = string(raw)
					return nil
				}
				return json.Unmarshal(raw, out)
			}
		} else if attempt >= 3 || ctx.Err() != nil {
			return err
		}
		if err := sleepCtx(ctx, time.Duration(attempt+1)*2*time.Second); err != nil {
			return err
		}
	}
}

func decodeAPIError(status int, raw []byte) error {
	var body struct {
		Error   string       `json:"error"`
		Message string       `json:"message"`
		Errors  []OrderIssue `json:"errors"`
	}
	_ = json.Unmarshal(raw, &body)
	if body.Message == "" {
		body.Message = strings.TrimSpace(string(raw))
	}
	return &APIError{Status: status, Code: body.Error, Message: body.Message, Details: body.Errors}
}

func isAPIError(err error, code string) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == code
}

// SetDisplayName completes the profile the server requires before a game.
func (c *gameClient) SetDisplayName(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodPut, "/api/auth/me", map[string]string{"displayName": name}, nil)
}

type GameDetail struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	// CalendarPosition is flattened; on the candidacy turn (Season then names
	// the winter it precedes) the league logs the phase.
	models.CalendarPosition
	Winner     string       `json:"winner"`
	Players    []PlayerSlot `json:"players"`
	InviteCode string       `json:"inviteCode"`
}

type PlayerSlot struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Submitted bool   `json:"submitted"`
}

func (c *gameClient) CreateGame(ctx context.Context, name, seed string, years, players int) (GameDetail, error) {
	var game GameDetail
	body := map[string]any{"name": name, "seed": seed, "years": years, "spectate": true, "players": players}
	err := c.do(ctx, http.MethodPost, "/api/games", body, &game)
	return game, err
}

func (c *gameClient) Game(ctx context.Context, id string) (GameDetail, error) {
	var game GameDetail
	err := c.do(ctx, http.MethodGet, "/api/games/"+id, nil, &game)
	return game, err
}

type JoinResult struct {
	Joined bool       `json:"joined"`
	Player PlayerSlot `json:"player"`
}

func (c *gameClient) Join(ctx context.Context, id, inviteCode string) (JoinResult, error) {
	var result JoinResult
	err := c.do(ctx, http.MethodPost, "/api/games/"+id+"/join", map[string]string{"inviteCode": inviteCode}, &result)
	return result, err
}

func (c *gameClient) Rules(ctx context.Context, id string) (string, error) {
	var text string
	err := c.do(ctx, http.MethodGet, "/api/games/"+id+"/rules", nil, &text)
	return text, err
}

func (c *gameClient) Map(ctx context.Context, id string) (MapData, error) {
	var data MapData
	err := c.do(ctx, http.MethodGet, "/api/games/"+id+"/map", nil, &data)
	return data, err
}

// StateView is the state a house sees: the calendar position decoded once, and
// the rest of the document as the prompt renders it.
type StateView struct {
	models.CalendarPosition
	Raw map[string]any
}

// UnmarshalJSON reads the calendar position and the whole document from one
// body.
func (s *StateView) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &s.CalendarPosition); err != nil {
		return err
	}
	return json.Unmarshal(data, &s.Raw)
}

func (c *gameClient) State(ctx context.Context, id string) (StateView, error) {
	var state StateView
	err := c.do(ctx, http.MethodGet, "/api/games/"+id+"/state", nil, &state)
	return state, err
}

func (c *gameClient) Report(ctx context.Context, id string, index int) (map[string]any, error) {
	var report map[string]any
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/api/games/%s/reports/%d", id, index), nil, &report)
	return report, err
}

func (c *gameClient) ReportCount(ctx context.Context, id string) (int, error) {
	var list []json.RawMessage
	err := c.do(ctx, http.MethodGet, "/api/games/"+id+"/reports", nil, &list)
	return len(list), err
}

// Orders is the body of an order submission.
type Orders struct {
	Chains  []ChainOrder  `json:"chains"`
	Winter  []WinterOrder `json:"winter"`
	Special []DeckOrder   `json:"special,omitempty"`
}

type ChainOrder struct {
	Noble string `json:"noble"`
	Text  string `json:"text"`
}

type WinterOrder struct {
	Lines string `json:"lines"`
}

type DeckOrder struct {
	Text string `json:"text"`
}

func (c *gameClient) Submit(ctx context.Context, id string, orders Orders) error {
	if orders.Chains == nil {
		orders.Chains = []ChainOrder{}
	}
	if orders.Winter == nil {
		orders.Winter = []WinterOrder{}
	}
	return c.do(ctx, http.MethodPost, "/api/games/"+id+"/orders", orders, nil)
}

// PreviewLine is one line of an orders preview: Status is applied, rejected,
// invalid or discard, Reason or Message tell why not.
type PreviewLine struct {
	Line    int    `json:"line"`
	Status  string `json:"status"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

// OrdersPreview is the dry run of a draft: what the engine would refuse or
// ignore, without submitting it.
type OrdersPreview struct {
	Errors []struct {
		Noble   string `json:"noble"`
		Line    int    `json:"line"`
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Warnings []struct {
		Noble   string `json:"noble"`
		Line    int    `json:"line"`
		Code    string `json:"code"`
		Message string `json:"message"`
		Level   string `json:"level"`
	} `json:"warnings"`
	Winter  []PreviewLine `json:"winter"`
	Special []PreviewLine `json:"special"`
}

// Issues lists, one per line, what the preview says would not work.
func (p OrdersPreview) Issues(orders Orders) []string {
	var issues []string
	for _, e := range p.Errors {
		issues = append(issues, fmt.Sprintf("error, noble %s line %d (%s): %s", e.Noble, e.Line, e.Code, e.Message))
	}
	for _, w := range p.Warnings {
		issues = append(issues, fmt.Sprintf("warning, noble %s line %d (%s): %s", w.Noble, w.Line, w.Code, w.Message))
	}
	describe := func(kind string, lines []PreviewLine, texts []string) {
		for _, line := range lines {
			if line.Status == "" || line.Status == "applied" {
				continue
			}
			text := ""
			if line.Line >= 1 && line.Line <= len(texts) {
				text = texts[line.Line-1]
			}
			reason := line.Reason
			if line.Message != "" {
				reason += " " + line.Message
			}
			issues = append(issues, fmt.Sprintf("%s line %d %q is %s: %s", kind, line.Line, text, line.Status, strings.TrimSpace(reason)))
		}
	}
	var special []string
	for _, s := range orders.Special {
		special = append(special, s.Text)
	}
	var winter []string
	for _, w := range orders.Winter {
		winter = append(winter, strings.Split(w.Lines, "\n")...)
	}
	describe("card", p.Special, special)
	describe("winter", p.Winter, winter)
	return issues
}

// Preview dry-runs a draft of orders.
func (c *gameClient) Preview(ctx context.Context, id string, orders Orders) (OrdersPreview, error) {
	if orders.Chains == nil {
		orders.Chains = []ChainOrder{}
	}
	if orders.Winter == nil {
		orders.Winter = []WinterOrder{}
	}
	var preview OrdersPreview
	err := c.do(ctx, http.MethodPost, "/api/games/"+id+"/orders/preview", orders, &preview)
	return preview, err
}

// serverVersion reads the build version of the server once it has answered: it
// is constant for the life of the process. A failed read is not remembered.
func (c *gameClient) serverVersion(ctx context.Context) (string, error) {
	c.versionMu.Lock()
	defer c.versionMu.Unlock()
	if c.version != "" {
		return c.version, nil
	}
	var body struct {
		Version string `json:"version"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/version", nil, &body); err != nil {
		return "", err
	}
	c.version = body.Version
	return c.version, nil
}

func (c *gameClient) ForceResolve(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, "/api/games/"+id+"/resolve", map[string]any{"force": true}, nil)
}

// ChatMessage mirrors the server message.
type ChatMessage struct {
	ID      string                  `json:"id"`
	Channel string                  `json:"channel"`
	Author  string                  `json:"authorHouseId"`
	Body    string                  `json:"body"`
	Turn    models.CalendarPosition `json:"turn"`
}

// Messages returns the newest messages of a channel ("public" or the other
// house for a private conversation), oldest first.
func (c *gameClient) Messages(ctx context.Context, id, channel string, limit int) ([]ChatMessage, error) {
	var reply struct {
		Messages []ChatMessage `json:"messages"`
	}
	query := url.Values{"channel": {channel}, "limit": {fmt.Sprint(limit)}}
	if err := c.do(ctx, http.MethodGet, "/api/games/"+id+"/messages?"+query.Encode(), nil, &reply); err != nil {
		return nil, err
	}
	// The server answers newest first.
	for left, right := 0, len(reply.Messages)-1; left < right; left, right = left+1, right-1 {
		reply.Messages[left], reply.Messages[right] = reply.Messages[right], reply.Messages[left]
	}
	return reply.Messages, nil
}

func (c *gameClient) PostMessage(ctx context.Context, id, channel, body string) error {
	return c.do(ctx, http.MethodPost, "/api/games/"+id+"/messages", map[string]string{"channel": channel, "body": body}, nil)
}

// MapData is the static map: borders and terrain of every territory.
type MapData struct {
	Territories []MapTerritory `json:"territories"`
	Regions     []MapRegion    `json:"regions"`
}

type MapTerritory struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Terrain string `json:"terrain"`
	Village bool   `json:"village"`
	// Borders lists the neighbors, each tagged with its kind: "none" (attack,
	// support and manoeuvre), "marsh" (support and manoeuvre), "lake"
	// (manoeuvre only) or "mountains" (nothing).
	Borders []MapBorder `json:"borders"`
}

// MapBorder is the border with a neighbor and what it allows.
type MapBorder struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// bordersOf lists the neighbors across borders of the given kind.
func (t MapTerritory) bordersOf(kind string) []string {
	var ids []string
	for _, border := range t.Borders {
		if border.Kind == kind {
			ids = append(ids, border.ID)
		}
	}
	return ids
}

type MapRegion struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Territories []string `json:"territories"`
}
