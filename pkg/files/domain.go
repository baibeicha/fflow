package files

import (
	"maps"
	"strings"
	"sync"
	"time"
)

// FileInfo stores file data for easy sorting, filtering, and pipeline processing.
type FileInfo struct {
	Path    string
	Name    string
	ModTime int64
	Size    int64
	IsDir   bool
	RelDir  string
}

// FolderSearchConfig stores rules on how to search for files.
type FolderSearchConfig struct {
	Paths           []string
	Recursively     bool
	MinSize         *int64
	MaxSize         *int64
	ValidExtensions map[string]bool
	BlackList       map[string]struct{}
	CollectDirs     bool
	Limit           *uint64
	Offset          *uint64
}

// FlowContext holds the state of the pipeline execution and mutates between steps.
type FlowContext struct {
	Files        []FileInfo
	Vars         map[string]string
	ExportedKeys map[string]struct{}
	Stats        TransferStats
	FailedFile   *FileInfo
	LastError    string
	MU           *sync.RWMutex
}

// SpawnChild creates a deep copy of the context variables and file headers to ensure thread safety in DAG execution.
func (ctx *FlowContext) SpawnChild() *FlowContext {
	newVars := make(map[string]string, len(ctx.Vars))
	maps.Copy(newVars, ctx.Vars)

	newExported := make(map[string]struct{}, len(ctx.ExportedKeys))
	maps.Copy(newExported, ctx.ExportedKeys)

	newFiles := make([]FileInfo, len(ctx.Files))
	copy(newFiles, ctx.Files)

	return &FlowContext{
		Files:        newFiles,
		Vars:         newVars,
		ExportedKeys: newExported,
		Stats:        TransferStats{},
		MU:           new(sync.RWMutex),
	}
}

// PipelineStep represents a single operation in the flow.
type PipelineStep struct {
	Action string            `yaml:"action"`
	Args   map[string]string `yaml:"args"`
	Export bool              `yaml:"export"`
}

// PipelineNode represents a single branch/node in the execution DAG.
type PipelineNode struct {
	ID           string         `yaml:"id"`
	DependsOn    []string       `yaml:"depends_on"`
	RunCondition string         `yaml:"run_condition"`
	Steps        []PipelineStep `yaml:"steps"`
}

// Pipeline represents the full flow execution plan.
type Pipeline struct {
	Env   map[string]string `yaml:"env"`
	Nodes []PipelineNode    `yaml:"nodes"`
	Steps []PipelineStep    `yaml:"steps"`
}

// TransferStats stores statistics for file transfer operations.
type TransferStats struct {
	Files int64
	Bytes int64
}

// Add combines two TransferStats.
func (s *TransferStats) Add(other *TransferStats) {
	s.Files += other.Files
	s.Bytes += other.Bytes
}

// NewFolderSearchConfig initializes a new configuration for folder traversal.
func NewFolderSearchConfig(recursively bool, paths ...string) *FolderSearchConfig {
	return &FolderSearchConfig{
		Paths:           paths,
		Recursively:     recursively,
		ValidExtensions: make(map[string]bool),
		MinSize:         nil,
		MaxSize:         nil,
		BlackList:       make(map[string]struct{}),
		CollectDirs:     false,
	}
}

// AddToBlackList appends paths to the exclusion list.
func (fs *FolderSearchConfig) AddToBlackList(paths ...string) {
	for _, p := range paths {
		fs.BlackList[p] = struct{}{}
	}
}

// IsBlacklisted checks if the specified path or name matches any blacklist entry.
func (fs *FolderSearchConfig) IsBlacklisted(path string, name string) bool {
	if len(fs.BlackList) == 0 {
		return false
	}

	if _, ok := fs.BlackList[name]; ok {
		return true
	}

	for bad := range fs.BlackList {
		if strings.Contains(path, bad) {
			return true
		}
	}
	return false
}

// SearchForExtensions adds extensions to the valid extensions map.
func (fs *FolderSearchConfig) SearchForExtensions(extensions ...string) {
	for _, ext := range extensions {
		ext = strings.ToLower(ext)
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		fs.ValidExtensions[ext] = true
	}
}

// SetMinSize configures the minimum required file size.
func (fs *FolderSearchConfig) SetMinSize(size int64) {
	fs.MinSize = &size
}

// SetMaxSize configures the maximum allowed file size.
func (fs *FolderSearchConfig) SetMaxSize(size int64) {
	fs.MaxSize = &size
}

// SetLimit sets the maximum number of files to process.
func (fs *FolderSearchConfig) SetLimit(limit uint64) {
	fs.Limit = &limit
}

// SetOffset specifies the starting offset for files collection.
func (fs *FolderSearchConfig) SetOffset(offset uint64) {
	fs.Offset = &offset
}

// CheckSizeNotFits verifies if a given size falls outside the defined size bounds.
func (fs *FolderSearchConfig) CheckSizeNotFits(size int64) bool {
	if fs.MinSize != nil && size < *fs.MinSize {
		return true
	}
	if fs.MaxSize != nil && size > *fs.MaxSize {
		return true
	}
	return false
}

// SetSize applies both minimum and maximum bounds for the file search.
func (fs *FolderSearchConfig) SetSize(minSize int64, maxSize int64) {
	fs.MinSize = &minSize
	fs.MaxSize = &maxSize
}

// SetRecursively toggles recursive folder traversal.
func (fs *FolderSearchConfig) SetRecursively(recursively bool) {
	fs.Recursively = recursively
}

// SizeFromUnit parses size multiplier logic natively without inline comments.
func SizeFromUnit(size int64, unit string) int64 {
	switch unit {
	case "", "b":
		return size
	case "kb":
		return size * 1024
	case "mb":
		return size * 1024 * 1024
	case "gb":
		return size * 1024 * 1024 * 1024
	case "tb":
		return size * 1024 * 1024 * 1024 * 1024
	case "pb":
		return size * 1024 * 1024 * 1024 * 1024 * 1024
	default:
		return size
	}
}

// SortField defines the property by which files should be sorted.
type SortField byte

const (
	SortByName SortField = iota
	SortByModTime
	SortBySize
)

// SortOrder specifies whether sorting should be ascending or descending.
type SortOrder byte

const (
	Ascending SortOrder = iota
	Descending
)

// SortCriteria is a single sort condition.
type SortCriteria struct {
	Field SortField
	Order SortOrder
}

// MultiSorter stores a chain of sorting criteria.
type MultiSorter struct {
	Criteria []SortCriteria
}

// NewSortCriteria creates a newly constructed SortCriteria.
func NewSortCriteria(field SortField, order SortOrder) *SortCriteria {
	return &SortCriteria{
		Field: field,
		Order: order,
	}
}

// NewMultiSorter builds a MultiSorter given variadic criteria arguments.
func NewMultiSorter(criteria ...SortCriteria) *MultiSorter {
	return &MultiSorter{
		Criteria: criteria,
	}
}

// StatsConfig defines which metrics should be collected.
type StatsConfig struct {
	CountLines      bool
	CountWords      bool
	CountChars      bool
	CountCharsNoSpc bool
}

// DefaultStatsConfig includes all basic counters.
var DefaultStatsConfig = &StatsConfig{
	CountLines: true,
	CountWords: true,
	CountChars: true,
}

// FileStats stores counting results for a single file or group of files.
type FileStats struct {
	Files             int64
	Lines             int64
	Words             int64
	Characters        int64
	CharactersNoSpace int64
	Bytes             int64
}

// Add combines accumulated FileStats securely.
func (s *FileStats) Add(other *FileStats) {
	s.Files += other.Files
	s.Lines += other.Lines
	s.Words += other.Words
	s.Characters += other.Characters
	s.CharactersNoSpace += other.CharactersNoSpace
	s.Bytes += other.Bytes
}

// Reset clears the internal counters for a FileStats struct.
func (s *FileStats) Reset() {
	s.Files = 0
	s.Lines = 0
	s.Words = 0
	s.Characters = 0
	s.CharactersNoSpace = 0
	s.Bytes = 0
}

// Clone constructs a deeply independent copy of FileStats.
func (s *FileStats) Clone() *FileStats {
	return &FileStats{
		Files:             s.Files,
		Lines:             s.Lines,
		Words:             s.Words,
		Characters:        s.Characters,
		CharactersNoSpace: s.CharactersNoSpace,
		Bytes:             s.Bytes,
	}
}

// MergeConfig stores merging, searching, and sorting settings.
type MergeConfig struct {
	IncludeFilePath bool
	IncludeFileName bool
	Separator       string
	CountLines      bool
	CountWords      bool
	CountChars      bool
	CountCharsNoSpc bool
}

// CompressConfig defines the parameters for the compression pipeline step.
type CompressConfig struct {
	Format   string
	Output   string
	BaseDirs []string
	Level    string
}

// ExtractConfig defines the parameters for the extraction pipeline step.
type ExtractConfig struct {
	Dest         string
	Conflict     string
	Recursive    bool
	DeleteSource bool
}

// ExtractContext holds the state during the iterative extraction process.
type ExtractContext struct {
	FinalFiles    []FileInfo
	Intermediates map[string]struct{}
	Mu            sync.Mutex
	FirstErr      error
	FailedFile    *FileInfo
}

// NetworkConfig defines common parameters for network nodes.
type NetworkConfig struct {
	Method     string
	Retries    int
	RetryDelay time.Duration
	Timeout    time.Duration
	Headers    map[string]string
	MaxSize    int64 // 0 = unlimited
}

// DownloadConfig defines specific settings for the download step.
type DownloadConfig struct {
	NetworkConfig
	URLs []string
	Dest string
}

// UploadConfig defines specific settings for the upload step.
type UploadConfig struct {
	NetworkConfig
	BaseURL string
}
