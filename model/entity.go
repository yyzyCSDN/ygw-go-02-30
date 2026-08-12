package model

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Bin is the canonical record managed by Bin Layout.
type Bin struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Status    string            `json:"status"`
	Priority  int               `json:"priority"`
	Amount    int64             `json:"amount"`
	Active    bool              `json:"active"`
	Version   uint64            `json:"version"`
	Tags      []string          `json:"tags,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (value Bin) Clone() Bin {
	value.Tags = append([]string(nil), value.Tags...)
	value.Metadata = cloneMetadata(value.Metadata)
	return value
}

func (value Bin) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fmt.Errorf("bin id is empty")
	}
	if strings.TrimSpace(value.Name) == "" {
		return fmt.Errorf("bin name is empty")
	}
	if value.Priority < 0 {
		return fmt.Errorf("bin priority cannot be negative")
	}
	if value.Amount < 0 {
		return fmt.Errorf("bin amount cannot be negative")
	}
	for key := range value.Metadata {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("bin metadata contains a blank key")
		}
	}
	return nil
}

func (value Bin) HasTag(tag string) bool {
	tag = normalizeToken(tag)
	for _, candidate := range value.Tags {
		if normalizeToken(candidate) == tag {
			return true
		}
	}
	return false
}

func (value Bin) MetadataValue(key string) (string, bool) {
	result, ok := value.Metadata[key]
	return result, ok
}

func (value Bin) WithTag(tag string) Bin {
	copy := value.Clone()
	tag = normalizeToken(tag)
	if tag == "" || copy.HasTag(tag) {
		return copy
	}
	copy.Tags = append(copy.Tags, tag)
	sort.Strings(copy.Tags)
	return copy
}

func (value Bin) WithoutTag(tag string) Bin {
	copy := value.Clone()
	tag = normalizeToken(tag)
	filtered := copy.Tags[:0]
	for _, candidate := range copy.Tags {
		if normalizeToken(candidate) != tag {
			filtered = append(filtered, candidate)
		}
	}
	copy.Tags = append([]string(nil), filtered...)
	return copy
}

func (value Bin) WithMetadata(key, content string) Bin {
	copy := value.Clone()
	if copy.Metadata == nil {
		copy.Metadata = map[string]string{}
	}
	copy.Metadata[strings.TrimSpace(key)] = content
	return copy
}

func (value Bin) Touch(now time.Time) Bin {
	copy := value.Clone()
	if copy.CreatedAt.IsZero() {
		copy.CreatedAt = now
	}
	copy.UpdatedAt = now
	copy.Version++
	return copy
}

func NormalizeTags(tags []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = normalizeToken(tag)
		if tag == "" {
			continue
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		result = append(result, tag)
	}
	sort.Strings(result)
	return result
}

func cloneMetadata(input map[string]string) map[string]string {
	if input == nil {
		return nil
	}
	result := make(map[string]string, len(input))
	for key, value := range input {
		result[key] = value
	}
	return result
}

func normalizeToken(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
