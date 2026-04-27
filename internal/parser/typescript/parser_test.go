package typescript

import (
	"context"
	"testing"

	"github.com/chati/architect/pkg/types"
)

func TestParser_Parse(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name        string
		path        string
		content     string
		minNodes    int  // MVP parser may find duplicates, so check minimum
		minDeps     int
		checkLayer  string
	}{
		{
			name: "simple imports",
			path: "src/components/Button.tsx",
			content: `
import React from 'react';
import { useState } from 'react';
import { apiClient } from '../api/client';

export function Button() {
	return <button>Click</button>;
}
`,
			minNodes:   3,
			minDeps:    1,
			checkLayer: "ui",
		},
		{
			name: "class component",
			path: "src/services/UserService.ts",
			content: `
import { BaseService } from './BaseService';
import type { User } from '../types';

export class UserService extends BaseService {
	async getUser(id: string): Promise<User> {
		return this.fetch("/users/" + id);
	}
}

export interface UserRepository {
	findById(id: string): Promise<User>;
}
`,
			minNodes:   4,
			minDeps:    1,
			checkLayer: "service",
		},
		{
			name: "react component",
			path: "src/components/LoginForm.tsx",
			content: `
import React, { useState } from 'react';
import { useAuth } from '../hooks/useAuth';

export const LoginForm: React.FC = () => {
	const [email, setEmail] = useState('');
	const { login } = useAuth();

	return <form>...</form>;
};
`,
			minNodes:   2,
			minDeps:    1,
			checkLayer: "ui",
		},
		{
			name: "multiple exports",
			path: "src/utils/helpers.ts",
			content: `
export function formatDate(date: Date): string {
	return date.toISOString();
}

export const CONSTANTS = {
	API_URL: 'https://api.example.com'
};

export class Formatter {
	static currency(value: number): string {
		return "$" + value;
	}
}
`,
			minNodes: 3,
			minDeps:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := types.File{
				Path:    tt.path,
				Content: []byte(tt.content),
			}

			result, err := parser.Parse(context.Background(), file)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			// Check minimum dependencies found
			if len(result.Dependencies) < tt.minDeps {
				t.Errorf("Parse() Dependencies = %v, want at least %v", len(result.Dependencies), tt.minDeps)
			}

			// Check minimum nodes found
			if len(result.Nodes) < tt.minNodes {
				t.Errorf("Parse() Nodes = %v, want at least %v", len(result.Nodes), tt.minNodes)
			}

			// Check layer inference
			if tt.checkLayer != "" && len(result.Nodes) > 0 {
				layer := result.Nodes[0].Architecture.Layer
				if layer != tt.checkLayer {
					t.Errorf("Layer = %v, want %v", layer, tt.checkLayer)
				}
			}

			// Log nodes for debugging
			t.Logf("Found %d nodes, %d dependencies:", len(result.Nodes), len(result.Dependencies))
			for _, n := range result.Nodes {
				t.Logf("  - %s (%s) layer=%s exported=%v", n.Name, n.Type, n.Architecture.Layer, n.Architecture.IsPublic)
			}
		})
	}
}

func TestParser_DetectFramework(t *testing.T) {
	parser := NewParser()

	framework, confidence := parser.DetectFramework("/fake/path")
	
	// Currently returns default values
	if framework != "react" {
		t.Errorf("DetectFramework() framework = %v, want react", framework)
	}
	if confidence != 0.6 {
		t.Errorf("DetectFramework() confidence = %v, want 0.6", confidence)
	}
}

func TestInferLayerFromPath(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"src/components/Button.tsx", "ui"},
		{"src/ui/Button.tsx", "ui"},
		{"src/api/routes.ts", "api"},
		{"src/services/UserService.ts", "service"},
		{"src/domain/User.ts", "service"},
		{"src/db/schema.ts", "data"},
		{"src/utils/helpers.ts", "platform"},
		{"random/file.ts", "service"}, // default
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := inferLayerFromPath(tt.path)
			if got != tt.want {
				t.Errorf("inferLayerFromPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestIsComponent(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"Button", true},
		{"UserService", true},
		{"formatDate", false},
		{"CONSTANTS", true}, // Uppercase
		{"useState", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isComponent(tt.name)
			if got != tt.want {
				t.Errorf("isComponent(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestParser_ParseBatch(t *testing.T) {
	parser := NewParser()

	files := []types.File{
		{
			Path:    "src/a.ts",
			Content: []byte("export const a = 1;"),
		},
		{
			Path:    "src/b.ts",
			Content: []byte("export const b = 2;"),
		},
	}

	results, err := parser.ParseBatch(context.Background(), files)
	if err != nil {
		t.Fatalf("ParseBatch() error = %v", err)
	}

	if len(results) != 2 {
		t.Errorf("ParseBatch() returned %d results, want 2", len(results))
	}
}
