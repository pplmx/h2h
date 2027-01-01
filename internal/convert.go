package internal

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BurntSushi/toml"
	"golang.org/x/sync/errgroup"
	"gopkg.in/yaml.v3"
)

// Direction represents the conversion direction
type Direction string

// Format represents the front matter format
type Format string

// Conversion directions and formats
const (
	DirectionHexoToHugo Direction = "hexo2hugo"
	DirectionHugoToHexo Direction = "hugo2hexo"

	FormatYAML Format = "yaml"
	FormatTOML Format = "toml"

	DefaultFileExtension     = ".md"
	FrontMatterDelimiter     = "---"
	TOMLFrontMatterDelimiter = "+++"
)

// Common errors
var (
	ErrInvalidMarkdown      = errors.New("invalid markdown: missing front matter delimiters")
	ErrUnsupportedFormat    = errors.New("unsupported format")
	ErrInvalidDirection     = errors.New("unsupported direction")
	ErrInvalidConcurrency   = errors.New("max concurrency must be greater than zero")
	ErrInvalidFileExtension = errors.New("file extension must not be empty")
	ErrInvalidTimezone      = errors.New("invalid timezone")
	ErrNumericOverflow      = errors.New("numeric overflow")
	ErrInvalidPath          = errors.New("invalid path")
)

// Config holds the conversion configuration
type Config struct {
	SourceFormat        Format
	TargetFormat        Format
	FileExtension       string
	MaxConcurrency      int
	ConversionDirection Direction
	Timezone            string
}

// Validate checks the configuration before conversion starts.
func (c *Config) Validate() error {
	if c == nil {
		return nil
	}
	if err := validateFormatAndDirection(c); err != nil {
		return err
	}
	if c.MaxConcurrency < 1 {
		return fmt.Errorf("%w: %d", ErrInvalidConcurrency, c.MaxConcurrency)
	}
	extension, err := normalizeFileExtension(c.FileExtension)
	if err != nil {
		return err
	}
	c.FileExtension = extension
	if _, err := resolveTimezone(c.Timezone); err != nil {
		return err
	}
	return nil
}

func normalizeFileExtension(extension string) (string, error) {
	extension = strings.TrimSpace(extension)
	if extension == "" {
		return "", ErrInvalidFileExtension
	}
	extension = strings.TrimPrefix(extension, ".")
	if extension == "" || strings.HasPrefix(extension, ".") || strings.ContainsAny(extension, "/\\ \t\r\n") {
		return "", fmt.Errorf("%w: %q", ErrInvalidFileExtension, extension)
	}
	return "." + extension, nil
}

func validateDirectories(srcDir, dstDir string) (string, string, error) {
	if strings.TrimSpace(srcDir) == "" {
		return "", "", fmt.Errorf("%w: source directory must not be empty", ErrInvalidPath)
	}
	if strings.TrimSpace(dstDir) == "" {
		return "", "", fmt.Errorf("%w: destination directory must not be empty", ErrInvalidPath)
	}

	srcAbs, err := filepath.Abs(srcDir)
	if err != nil {
		return "", "", fmt.Errorf("getting absolute source path: %w", err)
	}
	dstAbs, err := filepath.Abs(dstDir)
	if err != nil {
		return "", "", fmt.Errorf("getting absolute destination path: %w", err)
	}

	srcInfo, err := os.Stat(srcAbs)
	if err != nil {
		return "", "", fmt.Errorf("stat source directory %s: %w", srcDir, err)
	}
	if !srcInfo.IsDir() {
		return "", "", fmt.Errorf("%w: source %s is not a directory", ErrInvalidPath, srcDir)
	}
	if samePath(srcAbs, dstAbs) {
		return "", "", fmt.Errorf("%w: source and destination must differ (%s)", ErrInvalidPath, srcAbs)
	}

	if info, err := os.Stat(dstAbs); err == nil {
		if !info.IsDir() {
			return "", "", fmt.Errorf("%w: destination %s exists and is not a directory", ErrInvalidPath, dstDir)
		}
		if os.SameFile(srcInfo, info) {
			return "", "", fmt.Errorf("%w: source and destination must differ (%s)", ErrInvalidPath, srcDir)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", "", fmt.Errorf("stat destination directory %s: %w", dstDir, err)
	}

	return srcAbs, dstAbs, nil
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// ConversionError wraps errors that occur during conversion
type ConversionError struct {
	SourceFile string
	Err        error
}

// FormatHandler interface for handling different front matter formats
type FormatHandler interface {
	Unmarshal(data []byte, v interface{}) error
	Marshal(w io.Writer, v interface{}) error
}

// Error returns the error string
func (e *ConversionError) Error() string {
	return fmt.Sprintf("converting file %s: %v", e.SourceFile, e.Err)
}

// Unwrap returns the wrapped error
func (e *ConversionError) Unwrap() error {
	return e.Err
}

// YAMLHandler implements FormatHandler for YAML
type YAMLHandler struct{}

// TOMLHandler implements FormatHandler for TOML
type TOMLHandler struct{}

// Unmarshal parses YAML data
func (h YAMLHandler) Unmarshal(data []byte, v interface{}) error {
	return yaml.Unmarshal(data, v)
}

// Marshal serializes data to YAML
func (h YAMLHandler) Marshal(w io.Writer, v interface{}) error {
	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(4)
	if err := encoder.Encode(v); err != nil {
		_ = encoder.Close()
		return err
	}
	return encoder.Close()
}

// Unmarshal parses TOML data
func (h TOMLHandler) Unmarshal(data []byte, v interface{}) error {
	return toml.Unmarshal(data, v)
}

// Marshal serializes data to TOML
func (h TOMLHandler) Marshal(w io.Writer, v interface{}) error {
	return toml.NewEncoder(w).Encode(v)
}

// Pre-initialized format handlers and key mappings
var (
	formatHandlers = map[Format]FormatHandler{
		FormatYAML: YAMLHandler{},
		FormatTOML: TOMLHandler{},
	}

	keyMappings = map[Direction]map[string]string{
		DirectionHexoToHugo: {
			"permalink": "slug",
			"updated":   "lastmod",
			"sticky":    "weight",
		},
		DirectionHugoToHexo: {
			"slug":    "permalink",
			"lastmod": "updated",
			"weight":  "sticky",
		},
	}
)

// NewDefaultConfig returns a default configuration
func NewDefaultConfig() *Config {
	return &Config{
		SourceFormat:        FormatYAML,
		TargetFormat:        FormatYAML,
		FileExtension:       DefaultFileExtension,
		MaxConcurrency:      runtime.NumCPU(),
		ConversionDirection: DirectionHexoToHugo,
		Timezone:            "UTC",
	}
}

// FrontMatterConverter handles front matter conversion
type FrontMatterConverter struct {
	keyMap        map[string]string
	sourceFormat  Format
	targetFormat  Format
	sourceHandler FormatHandler
	targetHandler FormatHandler
	location      *time.Location
}

// NewFrontMatterConverter creates a new FrontMatterConverter
func NewFrontMatterConverter(cfg *Config) (*FrontMatterConverter, error) {
	if cfg == nil {
		cfg = NewDefaultConfig()
	}
	if err := validateFormatAndDirection(cfg); err != nil {
		return nil, err
	}

	sourceHandler, ok := formatHandlers[cfg.SourceFormat]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedFormat, cfg.SourceFormat)
	}

	targetHandler, ok := formatHandlers[cfg.TargetFormat]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedFormat, cfg.TargetFormat)
	}

	keyMap := keyMappings[cfg.ConversionDirection]
	if keyMap == nil {
		keyMap = make(map[string]string)
	}
	location, err := resolveTimezone(cfg.Timezone)
	if err != nil {
		return nil, err
	}

	return &FrontMatterConverter{
		keyMap:        keyMap,
		sourceFormat:  cfg.SourceFormat,
		targetFormat:  cfg.TargetFormat,
		sourceHandler: sourceHandler,
		targetHandler: targetHandler,
		location:      location,
	}, nil
}

func resolveTimezone(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrInvalidTimezone, name)
	}
	return location, nil
}

func validateFormatAndDirection(cfg *Config) error {
	if cfg == nil {
		return nil
	}
	if _, ok := formatHandlers[cfg.SourceFormat]; !ok {
		return fmt.Errorf("%w: %s", ErrUnsupportedFormat, cfg.SourceFormat)
	}
	if _, ok := formatHandlers[cfg.TargetFormat]; !ok {
		return fmt.Errorf("%w: %s", ErrUnsupportedFormat, cfg.TargetFormat)
	}
	switch cfg.ConversionDirection {
	case DirectionHexoToHugo, DirectionHugoToHexo:
	default:
		return fmt.Errorf("%w: %s", ErrInvalidDirection, cfg.ConversionDirection)
	}
	return nil
}

func validateConfig(cfg *Config) error {
	return cfg.Validate()
}

func delimiterFor(format Format) string {
	if format == FormatTOML {
		return TOMLFrontMatterDelimiter
	}
	return FrontMatterDelimiter
}

// splitFrontMatter splits content into its front matter and body. Delimiters
// must occupy their own line, so values containing "---" are not truncated.
func splitFrontMatter(content, delimiter string) (string, string, error) {
	content = strings.TrimPrefix(content, "\ufeff")
	nl := strings.IndexByte(content, '\n')
	if nl < 0 || strings.TrimRight(strings.TrimSuffix(content[:nl], "\r"), " \t") != delimiter {
		return "", "", ErrInvalidMarkdown
	}

	rest := content[nl+1:]
	offset := 0
	for offset <= len(rest) {
		lineEnd := strings.IndexByte(rest[offset:], '\n')
		end := len(rest)
		if lineEnd >= 0 {
			end = offset + lineEnd
		}
		line := strings.TrimRight(strings.TrimSuffix(rest[offset:end], "\r"), " \t")
		if line == delimiter {
			body := ""
			if end < len(rest) {
				// Drop the newline that terminates the closing delimiter line;
				// the returned body starts at the first byte after that line.
				body = rest[end+1:]
			}
			return rest[:offset], body, nil
		}
		if lineEnd < 0 {
			break
		}
		offset = end + 1
	}
	return "", "", ErrInvalidMarkdown
}

// normalizeBodySpacing applies the output spacing contract: bodies with one or
// two leading line breaks after the closing delimiter line get two extra
// newlines (preserving the historical 1->3 and 2->4 layouts); bodies with zero
// or three or more leading line breaks are preserved. All non-leading body
// bytes are left untouched.
func normalizeBodySpacing(body string) string {
	leading := countLeadingLineBreaks(body)
	if leading == 0 || leading >= 3 {
		return body
	}
	newline := "\n"
	if strings.HasPrefix(body, "\r\n") {
		newline = "\r\n"
	}
	return strings.Repeat(newline, 2) + body
}

func countLeadingLineBreaks(body string) int {
	count := 0
	for i := 0; i < len(body); {
		switch {
		case body[i] == '\n':
			count++
			i++
		case body[i] == '\r' && i+1 < len(body) && body[i+1] == '\n':
			count++
			i += 2
		default:
			return count
		}
	}
	return count
}

// ConvertFrontMatter converts front matter between formats
func (fmc *FrontMatterConverter) ConvertFrontMatter(frontMatter string) (string, error) {
	frontMatterMap := make(map[string]interface{})

	// Parse source format
	if err := fmc.unmarshalFrontMatter([]byte(frontMatter), &frontMatterMap); err != nil {
		return "", fmt.Errorf("unmarshaling front matter: %w", err)
	}

	// Apply key mappings in a deterministic order and reject collisions.
	convertedMap := make(map[string]interface{}, len(frontMatterMap))
	convertedKeys := make(map[string]string, len(frontMatterMap))
	keys := make([]string, 0, len(frontMatterMap))
	for key := range frontMatterMap {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := frontMatterMap[key]
		targetKey := key
		if mapped, ok := fmc.keyMap[key]; ok {
			targetKey = mapped
			if (key == "sticky" && fmc.keyMap != nil && fmc.keyMap["sticky"] == "weight") ||
				(key == "weight" && fmc.keyMap != nil && fmc.keyMap["weight"] == "sticky") {
				negated, err := negateNumber(value)
				if err != nil {
					return "", fmt.Errorf("mapping %s to %s: %w", key, targetKey, err)
				}
				value = negated
			}
		}
		if existing, ok := convertedKeys[targetKey]; ok {
			return "", fmt.Errorf("front matter key conflict: %q and %q both map to %q", existing, key, targetKey)
		}
		convertedKeys[targetKey] = key
		convertedMap[targetKey] = value
	}

	if fmc.targetFormat == FormatTOML {
		if err := rejectNilValues(convertedMap, ""); err != nil {
			return "", fmt.Errorf("marshaling front matter: %w", err)
		}
	}

	// Convert to target format
	var buf bytes.Buffer
	if err := fmc.targetHandler.Marshal(&buf, convertedMap); err != nil {
		return "", fmt.Errorf("marshaling front matter: %w", err)
	}

	delimiter := delimiterFor(fmc.targetFormat)
	return fmt.Sprintf("%s\n%s%s", delimiter, buf.String(), delimiter), nil
}

func (fmc *FrontMatterConverter) unmarshalFrontMatter(data []byte, out *map[string]interface{}) error {
	location := fmc.location
	if location == nil {
		location = time.UTC
	}
	if fmc.sourceFormat == FormatTOML {
		if err := fmc.sourceHandler.Unmarshal(data, out); err != nil {
			return err
		}
		for key, value := range *out {
			(*out)[key] = convertTOMLTimes(value, location)
		}
		return nil
	}

	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return err
	}
	if node.Kind == 0 || len(node.Content) == 0 {
		*out = map[string]interface{}{}
		return nil
	}
	if node.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("front matter must be a mapping")
	}
	if err := rewriteYAMLTimestamps(node.Content[0], location, make(map[*yaml.Node]bool)); err != nil {
		return err
	}
	if err := node.Decode(out); err != nil {
		return err
	}
	return nil
}

func convertTOMLTimes(value interface{}, location *time.Location) interface{} {
	switch v := value.(type) {
	case time.Time:
		return convertLocalTime(v, location)
	case map[string]interface{}:
		for key, child := range v {
			v[key] = convertTOMLTimes(child, location)
		}
		return v
	case []interface{}:
		for i, child := range v {
			v[i] = convertTOMLTimes(child, location)
		}
		return v
	case []map[string]interface{}:
		for i := range v {
			v[i] = convertTOMLTimes(v[i], location).(map[string]interface{})
		}
		return v
	default:
		return value
	}
}

func rewriteYAMLTimestamps(node *yaml.Node, location *time.Location, visited map[*yaml.Node]bool) error {
	if node == nil || visited[node] {
		return nil
	}
	visited[node] = true
	if node.Kind == yaml.AliasNode {
		return rewriteYAMLTimestamps(node.Alias, location, visited)
	}
	if node.Kind == yaml.ScalarNode {
		if node.Tag == "!!timestamp" {
			parsed, err := parseYAMLTimestamp(node.Value, location)
			if err != nil {
				return fmt.Errorf("parsing timestamp %q: %w", node.Value, err)
			}
			node.Value = parsed.Format(time.RFC3339Nano)
			return nil
		}
		// gopkg.in/yaml.v3 leaves unquoted offsetless T-separated datetimes
		// tagged as !!str with Style == 0; quoted and explicitly tagged values
		// have a non-zero Style.
		if node.Tag == "!!str" && node.Style == 0 {
			if parsed, ok := parseUnquotedLocalYAMLTimestamp(node.Value, location); ok {
				node.Tag = "!!timestamp"
				node.Value = parsed.Format(time.RFC3339Nano)
				return nil
			}
		}
	}
	for _, child := range node.Content {
		if err := rewriteYAMLTimestamps(child, location, visited); err != nil {
			return err
		}
	}
	return nil
}

func rejectNilValues(value interface{}, path string) error {
	if value == nil {
		if path == "" {
			path = "(root)"
		}
		return fmt.Errorf("TOML cannot represent nil value at %s", path)
	}
	switch v := value.(type) {
	case map[string]interface{}:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			childPath := key
			if path != "" {
				childPath = path + "." + key
			}
			if err := rejectNilValues(v[key], childPath); err != nil {
				return err
			}
		}
	case []interface{}:
		for i, child := range v {
			childPath := fmt.Sprintf("%s[%d]", path, i)
			if err := rejectNilValues(child, childPath); err != nil {
				return err
			}
		}
	case []map[string]interface{}:
		for i, child := range v {
			childPath := fmt.Sprintf("%s[%d]", path, i)
			if err := rejectNilValues(child, childPath); err != nil {
				return err
			}
		}
	}
	return nil
}

var timestampLayouts = []string{
	time.RFC3339Nano,
	"2006-1-2T15:04:05.999999999Z07:00",
	"2006-1-2t15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05Z07:00",
	"2006-01-02 15:04:05 -0700",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02T15:04",
	"2006-1-2 15:04Z07:00",
	"2006-1-2T15:04Z07:00",
	"2006-1-2 15:04:05.999999999",
	"2006-1-2 15:04:05",
	"2006-1-2T15:04:05",
	"2006-1-2 15:04",
	"2006-1-2T15:04",
	"2006-01-02",
	"2006-1-2",
}

func parseYAMLTimestamp(value string, location *time.Location) (time.Time, error) {
	var lastErr error
	for _, layout := range timestampLayouts {
		if strings.Contains(layout, "07") {
			if parsed, err := time.Parse(layout, value); err == nil {
				return parsed, nil
			}
			continue
		}
		if parsed, err := time.ParseInLocation(layout, value, location); err == nil {
			return parsed, nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("unsupported timestamp format")
	}
	return time.Time{}, lastErr
}

func parseUnquotedLocalYAMLTimestamp(value string, location *time.Location) (time.Time, bool) {
	if !strings.ContainsAny(value, "Tt") {
		return time.Time{}, false
	}
	for _, layout := range timestampLayouts {
		if strings.Contains(layout, "07") || !strings.ContainsAny(layout, "Tt") {
			continue
		}
		if parsed, err := time.ParseInLocation(layout, value, location); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func convertLocalTime(value time.Time, location *time.Location) time.Time {
	name := value.Location().String()
	if name != "datetime-local" && name != "date-local" {
		return value
	}
	return time.Date(value.Year(), value.Month(), value.Day(), value.Hour(), value.Minute(), value.Second(), value.Nanosecond(), location)
}

// negateNumber inverts numeric ordering. Hexo's sticky ranks higher values
// first, while Hugo's weight ranks lower values first.
func negateNumber(value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case int:
		if v != 0 && -v == v {
			return nil, fmt.Errorf("%w: cannot negate %d", ErrNumericOverflow, v)
		}
		return -v, nil
	case int8:
		if v != 0 && -v == v {
			return nil, fmt.Errorf("%w: cannot negate %d", ErrNumericOverflow, v)
		}
		return -v, nil
	case int16:
		if v != 0 && -v == v {
			return nil, fmt.Errorf("%w: cannot negate %d", ErrNumericOverflow, v)
		}
		return -v, nil
	case int32:
		if v != 0 && -v == v {
			return nil, fmt.Errorf("%w: cannot negate %d", ErrNumericOverflow, v)
		}
		return -v, nil
	case int64:
		if v != 0 && -v == v {
			return nil, fmt.Errorf("%w: cannot negate %d", ErrNumericOverflow, v)
		}
		return -v, nil
	case uint:
		return negateUint(uint64(v))
	case uint8:
		return negateUint(uint64(v))
	case uint16:
		return negateUint(uint64(v))
	case uint32:
		return negateUint(uint64(v))
	case uint64:
		return negateUint(v)
	case float32:
		return -v, nil
	case float64:
		return -v, nil
	default:
		return nil, fmt.Errorf("expected a number, got %T", value)
	}
}

func negateUint(value uint64) (interface{}, error) {
	if value > uint64(^uint64(0)>>1) {
		return nil, fmt.Errorf("%w: cannot negate %d", ErrNumericOverflow, value)
	}
	return -int64(value), nil
}

// MarkdownConverter handles Markdown file conversion
type MarkdownConverter struct {
	fmc *FrontMatterConverter
}

// NewMarkdownConverter creates a new MarkdownConverter
func NewMarkdownConverter(cfg *Config) (*MarkdownConverter, error) {
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		return nil, err
	}
	return &MarkdownConverter{fmc: fmc}, nil
}

// ConvertMarkdown converts a single Markdown file
func (mc *MarkdownConverter) ConvertMarkdown(r io.Reader, w io.Writer) error {
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		return fmt.Errorf("reading content: %w", err)
	}

	content := buf.String()
	frontMatter, body, err := splitFrontMatter(content, delimiterFor(mc.fmc.sourceFormat))
	if err != nil {
		return err
	}

	convertedFrontMatter, err := mc.fmc.ConvertFrontMatter(frontMatter)
	if err != nil {
		return fmt.Errorf("converting front matter: %w", err)
	}

	body = normalizeBodySpacing(body)

	writer := bufio.NewWriter(w)
	if _, err := writer.WriteString(convertedFrontMatter); err != nil {
		return err
	}
	if _, err := writer.WriteString("\n"); err != nil {
		return err
	}

	if _, err := writer.WriteString(body); err != nil {
		return err
	}

	return writer.Flush()
}

// FileProcessor encapsulates logic for processing a single file
type FileProcessor struct {
	converter *MarkdownConverter
	srcDir    string
	dstDir    string
	fileExt   string
}

// NewFileProcessor creates a new FileProcessor
func NewFileProcessor(converter *MarkdownConverter, srcDir, dstDir, fileExt string) *FileProcessor {
	if normalized, err := normalizeFileExtension(fileExt); err == nil {
		fileExt = normalized
	}
	return &FileProcessor{
		converter: converter,
		srcDir:    srcDir,
		dstDir:    dstDir,
		fileExt:   fileExt,
	}
}

// ProcessFile processes a single file conversion
func (fp *FileProcessor) ProcessFile(ctx context.Context, path string) (err error) {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Skip non-matching files
	if !strings.EqualFold(filepath.Ext(path), fp.fileExt) {
		return nil
	}

	// Determine target path
	relPath, err := filepath.Rel(fp.srcDir, path)
	if err != nil {
		return fmt.Errorf("getting relative path: %w", err)
	}
	dstPath := filepath.Join(fp.dstDir, relPath)

	// Ensure target directory exists
	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return fmt.Errorf("creating destination directory: %w", err)
	}

	// Open source file
	srcFile, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening source file: %w", err)
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return fmt.Errorf("stat source file: %w", err)
	}

	// Write to a temporary file and rename on success so a failed conversion
	// never truncates or removes an existing destination file.
	tmpFile, err := os.CreateTemp(filepath.Dir(dstPath), ".h2h-*")
	if err != nil {
		return fmt.Errorf("creating temporary destination file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}
	defer func() {
		if err != nil {
			cleanup()
		}
	}()

	// Convert content
	if err = fp.converter.ConvertMarkdown(srcFile, tmpFile); err != nil {
		return err
	}
	if err = tmpFile.Chmod(srcInfo.Mode().Perm()); err != nil {
		return fmt.Errorf("setting destination permissions: %w", err)
	}
	if err = tmpFile.Close(); err != nil {
		return fmt.Errorf("closing temporary destination file: %w", err)
	}
	if err = os.Rename(tmpPath, dstPath); err != nil {
		return fmt.Errorf("replacing destination file: %w", err)
	}
	return nil
}

// ConvertPosts converts all Markdown posts in the source directory to the target format
func ConvertPosts(srcDir, dstDir string, cfg *Config) error {
	if cfg == nil {
		cfg = NewDefaultConfig()
	}

	if err := validateConfig(cfg); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Create converter
	converter, err := NewMarkdownConverter(cfg)
	if err != nil {
		return fmt.Errorf("creating markdown converter: %w", err)
	}

	srcAbs, dstAbs, err := validateDirectories(srcDir, dstDir)
	if err != nil {
		return err
	}

	// Create file processor
	processor := NewFileProcessor(converter, srcAbs, dstAbs, cfg.FileExtension)

	// Setup error handling
	var (
		mu               sync.Mutex
		conversionErrors []*ConversionError
	)

	// Setup errgroup for concurrent processing
	g, ctx := errgroup.WithContext(context.Background())
	g.SetLimit(cfg.MaxConcurrency)

	// Track processed files count
	var fileCount atomic.Int64

	// Collect matching files first to avoid file system bottlenecks
	var files []string
	err = filepath.WalkDir(srcAbs, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if dstAbs != srcAbs && path == dstAbs {
				return filepath.SkipDir
			}
			return nil
		}

		if strings.EqualFold(filepath.Ext(path), cfg.FileExtension) {
			files = append(files, path)
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("walking source directory %s: %w", srcDir, err)
	}

	// Ensure destination directory exists only after all validation and source
	// walking succeed, so rejected runs leave no destination side effects.
	if err := os.MkdirAll(dstAbs, 0755); err != nil {
		return fmt.Errorf("creating destination directory %s: %w", dstDir, err)
	}
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "Warning: no files matching extension %q found under %s\n", cfg.FileExtension, srcDir)
	}

	// Process files concurrently
	for _, path := range files {
		path := path // Capture loop variable
		g.Go(func() error {
			if err := processor.ProcessFile(ctx, path); err != nil {
				mu.Lock()
				conversionErrors = append(conversionErrors, &ConversionError{SourceFile: path, Err: err})
				mu.Unlock()
				return nil // Continue processing other files
			}
			fileCount.Add(1)
			return nil
		})
	}

	// Wait for all goroutines to complete
	if err := g.Wait(); err != nil {
		return err
	}

	// Report results
	fmt.Printf("Processed %d files\n", fileCount.Load())

	// Report errors (if any)
	if len(conversionErrors) > 0 {
		sort.Slice(conversionErrors, func(i, j int) bool {
			return conversionErrors[i].SourceFile < conversionErrors[j].SourceFile
		})
		for _, err := range conversionErrors {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		return fmt.Errorf("encountered %d errors during conversion", len(conversionErrors))
	}

	return nil
}
