package mixer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileNode represents a file or directory node
type FileNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	IsDir    bool       `json:"is_dir"`
	Size     int64      `json:"size,omitempty"`
	Children []FileNode `json:"children,omitempty"`
}

// Scanner scans directories and generates structure
type Scanner struct {
	rootPath string
	files    []string
}

// NewScanner creates a new directory scanner
func NewScanner(rootPath string) *Scanner {
	return &Scanner{
		rootPath: rootPath,
		files:    make([]string, 0),
	}
}

// Scan performs directory traversal and returns document files
func (s *Scanner) Scan() ([]string, error) {
	err := filepath.Walk(s.rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip the root directory itself
		if path == s.rootPath {
			return nil
		}

		// Check if file has supported extension
		if !info.IsDir() && isDocumentFile(path) {
			s.files = append(s.files, path)
		}

		return nil
	})

	return s.files, err
}

// GenerateStructure creates a structure representation
func (s *Scanner) GenerateStructure(outputPath string) error {
	root, err := s.buildTree(s.rootPath)
	if err != nil {
		return fmt.Errorf("building tree: %w", err)
	}

	ext := filepath.Ext(outputPath)

	switch ext {
	case ".json":
		return s.writeJSON(outputPath, root)
	case ".md":
		return s.writeMarkdown(outputPath, root)
	default:
		return s.writePlainText(outputPath, root)
	}
}

func (s *Scanner) buildTree(path string) (*FileNode, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	node := &FileNode{
		Name:  filepath.Base(path),
		Path:  path,
		IsDir: info.IsDir(),
		Size:  info.Size(),
	}

	if info.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, err
		}

		for _, entry := range entries {
			childPath := filepath.Join(path, entry.Name())
			childNode, err := s.buildTree(childPath)
			if err != nil {
				continue // Skip errors for individual files
			}
			node.Children = append(node.Children, *childNode)
		}
	}

	return node, nil
}

func (s *Scanner) writeJSON(path string, root *FileNode) error {
	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}

func (s *Scanner) writeMarkdown(path string, root *FileNode) error {
	var sb strings.Builder
	sb.WriteString("# Directory Structure\n\n")
	sb.WriteString("```\n")
	s.writeTreeMarkdown(&sb, root, "", true)
	sb.WriteString("```\n")

	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func (s *Scanner) writePlainText(path string, root *FileNode) error {
	var sb strings.Builder
	sb.WriteString("Directory Structure\n")
	sb.WriteString(strings.Repeat("=", 50) + "\n\n")
	s.writeTreeText(&sb, root, "", true)

	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func (s *Scanner) writeTreeText(sb *strings.Builder, node *FileNode, prefix string, isLast bool) {
	marker := "├── "
	if isLast {
		marker = "└── "
	}

	if prefix != "" {
		sb.WriteString(prefix + marker)
	}

	if node.IsDir {
		sb.WriteString(fmt.Sprintf("%s/\n", node.Name))
	} else {
		sb.WriteString(fmt.Sprintf("%s (%d bytes)\n", node.Name, node.Size))
	}

	if node.IsDir && len(node.Children) > 0 {
		newPrefix := prefix
		if prefix != "" {
			if isLast {
				newPrefix += "    "
			} else {
				newPrefix += "│   "
			}
		}

		for i, child := range node.Children {
			isChildLast := i == len(node.Children)-1
			s.writeTreeText(sb, &child, newPrefix, isChildLast)
		}
	}
}

func (s *Scanner) writeTreeMarkdown(sb *strings.Builder, node *FileNode, prefix string, isLast bool) {
	s.writeTreeText(sb, node, prefix, isLast) // Same format
}

// isDocumentFile checks if file has supported extension
func isDocumentFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	supportedExts := map[string]bool{
		".xlsx": true,
		".docx": true,
		".pdf":  true,
		".txt":  true,
	}
	return supportedExts[ext]
}
