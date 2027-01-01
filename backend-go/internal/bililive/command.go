package bililive

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

type CommandKind string

const (
	CommandRequest CommandKind = "request"
	CommandSkip    CommandKind = "skip"
)

// Command is a parsed danmaku action recognized by Linkle.
type Command struct {
	Kind  CommandKind
	Query string
}

var bvidPattern = regexp.MustCompile(`BV[A-Za-z0-9]{10}`)

// ParseCommand parses supported Bilibili live danmaku commands:
//   - "点歌 <keyword or BV...>" (also accepts ":" / "：" separator)
//   - "切歌" (exact match after trimming whitespace to avoid chat false positives)
func ParseCommand(text string) (Command, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Command{}, false
	}
	if trimmed == "切歌" {
		return Command{Kind: CommandSkip}, true
	}
	if rest, ok := strings.CutPrefix(trimmed, "点歌"); ok {
		// Require a delimiter after "点歌" or a direct BV id so ordinary sentences
		// like "点歌系统真好用" do not falsely trigger requests.
		if rest == "" {
			return Command{}, false
		}
		first := rest[0]
		switch {
		case first == ' ' || first == '\t' || first == ':' || strings.HasPrefix(rest, "：") || strings.HasPrefix(rest, "　"):
			rest = strings.TrimLeft(rest, " \t:：　")
		case strings.HasPrefix(rest, "BV"):
			// Allow "点歌BV1xxxxxxxxxx" without space.
		default:
			return Command{}, false
		}
		query := strings.TrimSpace(rest)
		if query == "" {
			return Command{}, false
		}
		return Command{Kind: CommandRequest, Query: query}, true
	}
	return Command{}, false
}

// ExtractBilibiliBVID returns the first BV video id embedded in query, or "".
func ExtractBilibiliBVID(query string) string {
	return bvidPattern.FindString(query)
}

// CooldownTracker enforces per-viewer request rate limits without unbounded growth.
type CooldownTracker struct {
	mu      sync.Mutex
	entries map[int64]time.Time
}

func NewCooldownTracker() *CooldownTracker {
	return &CooldownTracker{entries: make(map[int64]time.Time)}
}

// Allow checks whether uid is outside cooldown at now; when allowed, it records now.
func (c *CooldownTracker) Allow(uid int64, now time.Time, cooldown time.Duration) bool {
	if cooldown <= 0 || uid <= 0 {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if last, ok := c.entries[uid]; ok && now.Sub(last) < cooldown {
		return false
	}
	if len(c.entries) >= 2048 {
		for id, ts := range c.entries {
			if now.Sub(ts) >= cooldown {
				delete(c.entries, id)
			}
		}
	}
	c.entries[uid] = now
	return true
}
