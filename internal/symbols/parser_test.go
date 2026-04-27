package symbols

import (
	"context"
	"testing"

	sitter "github.com/smacker/go-tree-sitter"
)

func TestGoParser(t *testing.T) {
	goCode := []byte(`
package main

import (
	"fmt"
	"os"
)

type User struct {
	Name string
	Age  int
}

func (u *User) Greet() string {
	return "Hello, " + u.Name
}

func main() {
	fmt.Println("Hello")
}
`)

	parser := NewParser()
	goParser := parser.parsers["go"]
	if goParser == nil {
		t.Fatal("Go parser not registered")
	}

	ts := sitter.NewParser()
	ts.SetLanguage(goParser.Language())
	tree, err := ts.ParseCtx(context.Background(), nil, goCode)
	if err != nil {
		t.Fatalf("Failed to parse Go code: %v", err)
	}

	symbols := goParser.Parse(goCode, tree)

	if len(symbols) == 0 {
		t.Fatal("Expected symbols to be extracted")
	}

	var foundFmtImport, foundOsImport bool
	var foundUserStruct, foundGreetMethod, foundMainFunc bool

	for _, sym := range symbols {
		switch {
		case sym.Kind == KindImport && sym.ImportPath == "fmt":
			foundFmtImport = true
		case sym.Kind == KindImport && sym.ImportPath == "os":
			foundOsImport = true
		case sym.Kind == KindStruct && sym.Name == "User":
			foundUserStruct = true
			if len(sym.Fields) != 2 {
				t.Errorf("Expected User struct to have 2 fields, got %d", len(sym.Fields))
			}
		case sym.Kind == KindMethod && sym.Name == "Greet":
			foundGreetMethod = true
			if sym.Receiver != "*User" {
				t.Errorf("Expected Greet method receiver to be *User, got %s", sym.Receiver)
			}
		case sym.Kind == KindFunction && sym.Name == "main":
			foundMainFunc = true
		}
	}

	if !foundFmtImport {
		t.Error("Expected to find fmt import")
	}
	if !foundOsImport {
		t.Error("Expected to find os import")
	}
	if !foundUserStruct {
		t.Error("Expected to find User struct")
	}
	if !foundGreetMethod {
		t.Error("Expected to find Greet method")
	}
	if !foundMainFunc {
		t.Error("Expected to find main function")
	}
}

func TestTypeScriptParser(t *testing.T) {
	tsCode := []byte(`
import { User } from './user';
import * as utils from './utils';

interface Person {
	name: string;
	age: number;
}

class UserService {
	private db: Database;

	constructor(db: Database) {
		this.db = db;
	}

	async getUser(id: string): Promise<User> {
		return this.db.find(id);
	}
}

function greet(name: string): string {
	return "Hello, " + name;
}

const add = (a: number, b: number): number => a + b;

enum Status {
	Active,
	Inactive
}
`)

	parser := NewParser()
	p := parser.parsers["typescript"]
	if p == nil {
		t.Fatal("TypeScript parser not registered")
	}

	ts := sitter.NewParser()
	ts.SetLanguage(p.Language())
	tree, err := ts.ParseCtx(context.Background(), nil, tsCode)
	if err != nil {
		t.Fatalf("Failed to parse TypeScript code: %v", err)
	}

	symbols := p.Parse(tsCode, tree)

	if len(symbols) == 0 {
		t.Fatal("Expected symbols to be extracted from TypeScript")
	}

	var foundUserImport, foundInterface, foundClass, foundFunction, foundArrowFunc, foundEnum bool

	for _, sym := range symbols {
		switch {
		case sym.Kind == KindImport && sym.ImportPath == "./user":
			foundUserImport = true
		case sym.Kind == KindInterface && sym.Name == "Person":
			foundInterface = true
		case sym.Kind == KindClass && sym.Name == "UserService":
			foundClass = true
		case sym.Kind == KindFunction && sym.Name == "greet":
			foundFunction = true
		case sym.Kind == KindFunction && sym.Name == "add":
			foundArrowFunc = true
		case sym.Kind == KindEnum && sym.Name == "Status":
			foundEnum = true
		}
	}

	if !foundUserImport {
		t.Error("Expected to find ./user import")
	}
	if !foundInterface {
		t.Error("Expected to find Person interface")
	}
	if !foundClass {
		t.Error("Expected to find UserService class")
	}
	if !foundFunction {
		t.Error("Expected to find greet function")
	}
	if !foundArrowFunc {
		t.Error("Expected to find add arrow function")
	}
	if !foundEnum {
		t.Error("Expected to find Status enum")
	}
}

func TestPythonParser(t *testing.T) {
	pyCode := []byte(`
import os
from typing import List, Optional

class User:
    def __init__(self, name: str, age: int):
        self.name = name
        self.age = age

    def greet(self) -> str:
        return f"Hello, {self.name}"

def process_users(users: List[User]) -> int:
    return len(users)

async def fetch_data(url: str) -> Optional[dict]:
    pass
`)

	parser := NewParser()
	p := parser.parsers["python"]
	if p == nil {
		t.Fatal("Python parser not registered")
	}

	ts := sitter.NewParser()
	ts.SetLanguage(p.Language())
	tree, err := ts.ParseCtx(context.Background(), nil, pyCode)
	if err != nil {
		t.Fatalf("Failed to parse Python code: %v", err)
	}

	symbols := p.Parse(pyCode, tree)

	if len(symbols) == 0 {
		t.Fatal("Expected symbols to be extracted from Python")
	}

	var foundOsImport, foundTypingImport, foundUserClass, foundInitMethod, foundGreetMethod, foundProcessFunc, foundFetchFunc bool

	for _, sym := range symbols {
		switch {
		case sym.Kind == KindImport && sym.ImportPath == "os":
			foundOsImport = true
		case sym.Kind == KindImport && sym.ImportPath == "typing":
			foundTypingImport = true
		case sym.Kind == KindClass && sym.Name == "User":
			foundUserClass = true
		case sym.Kind == KindMethod && sym.Name == "__init__":
			foundInitMethod = true
		case sym.Kind == KindMethod && sym.Name == "greet":
			foundGreetMethod = true
		case sym.Kind == KindFunction && sym.Name == "process_users":
			foundProcessFunc = true
		case sym.Kind == KindFunction && sym.Name == "fetch_data":
			foundFetchFunc = true
		}
	}

	if !foundOsImport {
		t.Error("Expected to find os import")
	}
	if !foundTypingImport {
		t.Error("Expected to find typing import")
	}
	if !foundUserClass {
		t.Error("Expected to find User class")
	}
	if !foundInitMethod {
		t.Error("Expected to find __init__ method")
	}
	if !foundGreetMethod {
		t.Error("Expected to find greet method")
	}
	if !foundProcessFunc {
		t.Error("Expected to find process_users function")
	}
	if !foundFetchFunc {
		t.Error("Expected to find fetch_data function")
	}
}

func TestRustParser(t *testing.T) {
	rustCode := []byte(`
use std::collections::HashMap;
use tokio::sync::RwLock;

struct User {
    name: String,
    age: u32,
}

enum Status {
    Active,
    Inactive,
}

trait Greeter {
    fn greet(&self) -> String;
}

impl User {
    fn new(name: String, age: u32) -> Self {
        User { name, age }
    }
}

impl Greeter for User {
    fn greet(&self) -> String {
        format!("Hello, {}", self.name)
    }
}

fn process(data: Vec<u8>) -> Result<String, Error> {
    Ok(String::new())
}
`)

	parser := NewParser()
	p := parser.parsers["rust"]
	if p == nil {
		t.Fatal("Rust parser not registered")
	}

	ts := sitter.NewParser()
	ts.SetLanguage(p.Language())
	tree, err := ts.ParseCtx(context.Background(), nil, rustCode)
	if err != nil {
		t.Fatalf("Failed to parse Rust code: %v", err)
	}

	symbols := p.Parse(rustCode, tree)

	if len(symbols) == 0 {
		t.Fatal("Expected symbols to be extracted from Rust")
	}

	var foundStdImport, foundUserStruct, foundStatusEnum, foundGreeterTrait, foundNewMethod, foundGreetMethod, foundProcessFunc bool

	for _, sym := range symbols {
		switch {
		case sym.Kind == KindImport && sym.ImportPath == "std::collections::HashMap":
			foundStdImport = true
		case sym.Kind == KindStruct && sym.Name == "User":
			foundUserStruct = true
			if len(sym.Fields) != 2 {
				t.Errorf("Expected User struct to have 2 fields, got %d", len(sym.Fields))
			}
		case sym.Kind == KindEnum && sym.Name == "Status":
			foundStatusEnum = true
		case sym.Kind == KindInterface && sym.Name == "Greeter":
			foundGreeterTrait = true
		case sym.Kind == KindMethod && sym.Name == "new":
			foundNewMethod = true
		case sym.Kind == KindMethod && sym.Name == "greet":
			foundGreetMethod = true
		case sym.Kind == KindFunction && sym.Name == "process":
			foundProcessFunc = true
		}
	}

	if !foundStdImport {
		t.Error("Expected to find std::collections::HashMap import")
	}
	if !foundUserStruct {
		t.Error("Expected to find User struct")
	}
	if !foundStatusEnum {
		t.Error("Expected to find Status enum")
	}
	if !foundGreeterTrait {
		t.Error("Expected to find Greeter trait")
	}
	if !foundNewMethod {
		t.Error("Expected to find new method")
	}
	if !foundGreetMethod {
		t.Error("Expected to find greet method")
	}
	if !foundProcessFunc {
		t.Error("Expected to find process function")
	}
}
