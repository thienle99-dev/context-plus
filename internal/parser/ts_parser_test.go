package parser

import (
	"testing"
)

func TestTypeScriptParser_ParseFunction(t *testing.T) {
	parser := NewTypeScriptParser()

	content := []byte(`
function greet(name: string): string {
	return "Hello, " + name;
}

async function fetchData() {
	const data = await fetch('/api/data');
	return data.json();
}

const add = (a: number, b: number) => a + b;
`)

	result, err := parser.Parse("test.ts", content)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	if len(result.Symbols) < 3 {
		t.Errorf("Expected at least 3 symbols, got %d", len(result.Symbols))
	}

	hasGreet := false
	hasFetchData := false
	hasAdd := false

	for _, sym := range result.Symbols {
		if sym.Name == "greet" && sym.Kind == "function" {
			hasGreet = true
		}
		if sym.Name == "fetchData" && sym.Kind == "function" {
			hasFetchData = true
		}
		if sym.Name == "add" && sym.Kind == "function" {
			hasAdd = true
		}
	}

	if !hasGreet {
		t.Error("Expected to find 'greet' function")
	}
	if !hasFetchData {
		t.Error("Expected to find 'fetchData' function")
	}
	if !hasAdd {
		t.Error("Expected to find 'add' arrow function")
	}
}

func TestTypeScriptParser_ParseClass(t *testing.T) {
	parser := NewTypeScriptParser()

	content := []byte(`
class User {
	constructor(public name: string) {}
	
	greet(): string {
		return "Hello, " + this.name;
	}
	
	static create(name: string): User {
		return new User(name);
	}
}
`)

	result, err := parser.Parse("test.ts", content)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	hasClass := false
	hasGreetMethod := false
	hasCreateMethod := false

	for _, sym := range result.Symbols {
		if sym.Name == "User" && sym.Kind == "class" {
			hasClass = true
		}
		if sym.Name == "greet" && sym.Kind == "method" {
			hasGreetMethod = true
		}
		if sym.Name == "create" && sym.Kind == "method" {
			hasCreateMethod = true
		}
	}

	if !hasClass {
		t.Error("Expected to find 'User' class")
	}
	if !hasGreetMethod {
		t.Error("Expected to find 'greet' method")
	}
	if !hasCreateMethod {
		t.Error("Expected to find 'create' static method")
	}
}

func TestTypeScriptParser_ParseInterface(t *testing.T) {
	parser := NewTypeScriptParser()

	content := []byte(`
interface Person {
	name: string;
	age: number;
	greet(): void;
}

type UserId = string | number;

enum Color {
	Red,
	Green,
	Blue
}
`)

	result, err := parser.Parse("test.ts", content)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	hasInterface := false
	hasType := false
	hasEnum := false

	for _, sym := range result.Symbols {
		if sym.Name == "Person" && sym.Kind == "interface" {
			hasInterface = true
		}
		if sym.Name == "UserId" && sym.Kind == "type" {
			hasType = true
		}
		if sym.Name == "Color" && sym.Kind == "enum" {
			hasEnum = true
		}
	}

	if !hasInterface {
		t.Error("Expected to find 'Person' interface")
	}
	if !hasType {
		t.Error("Expected to find 'UserId' type alias")
	}
	if !hasEnum {
		t.Error("Expected to find 'Color' enum")
	}
}

func TestJavaScriptParser_ParseES6(t *testing.T) {
	parser := NewJavaScriptParser()

	content := []byte(`
const greeting = "Hello";
let count = 0;

function increment() {
	count++;
}

const multiply = (a, b) => a * b;

class Calculator {
	add(a, b) {
		return a + b;
	}
}
`)

	result, err := parser.Parse("test.js", content)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	hasGreeting := false
	hasCount := false
	hasIncrement := false
	hasMultiply := false
	hasCalculator := false

	for _, sym := range result.Symbols {
		if sym.Name == "greeting" && sym.Kind == "constant" {
			hasGreeting = true
		}
		if sym.Name == "count" && sym.Kind == "variable" {
			hasCount = true
		}
		if sym.Name == "increment" && sym.Kind == "function" {
			hasIncrement = true
		}
		if sym.Name == "multiply" && sym.Kind == "function" {
			hasMultiply = true
		}
		if sym.Name == "Calculator" && sym.Kind == "class" {
			hasCalculator = true
		}
	}

	if !hasGreeting {
		t.Error("Expected to find 'greeting' constant")
	}
	if !hasCount {
		t.Error("Expected to find 'count' variable")
	}
	if !hasIncrement {
		t.Error("Expected to find 'increment' function")
	}
	if !hasMultiply {
		t.Error("Expected to find 'multiply' arrow function")
	}
	if !hasCalculator {
		t.Error("Expected to find 'Calculator' class")
	}
}

func TestTSXParser_ParseReactComponent(t *testing.T) {
	parser := NewTSXParser()

	content := []byte(`
import React from 'react';

interface Props {
	name: string;
}

const Greeting: React.FC<Props> = ({ name }) => {
	return <div>Hello, {name}!</div>;
};

function App() {
	return (
		<div>
			<Greeting name="World" />
		</div>
	);
}

export default App;
`)

	result, err := parser.Parse("test.tsx", content)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	hasProps := false
	hasGreeting := false
	hasApp := false

	for _, sym := range result.Symbols {
		if sym.Name == "Props" && sym.Kind == "interface" {
			hasProps = true
		}
		if sym.Name == "Greeting" {
			hasGreeting = true
		}
		if sym.Name == "App" && sym.Kind == "function" {
			hasApp = true
		}
	}

	if !hasProps {
		t.Error("Expected to find 'Props' interface")
	}
	if !hasGreeting {
		t.Error("Expected to find 'Greeting' component")
	}
	if !hasApp {
		t.Error("Expected to find 'App' function component")
	}
}
