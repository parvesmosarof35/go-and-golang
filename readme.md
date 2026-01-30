note-app/
├── cmd/server/main.go           # ✅ Clean entry point
├── internal/                    # ✅ Business logic
│   ├── auth/handlers.go        # ✅ Authentication
│   ├── note/handlers.go        # ✅ Note CRUD
│   ├── user/handlers.go        # ✅ User management
│   ├── config/config.go         # ✅ Configuration
│   ├── database/mongodb.go     # ✅ Database layer
│   └── middleware/auth.go       # ✅ JWT middleware
├── pkg/                         # ✅ Reusable components
│   ├── models/                  # ✅ Data models
│   └── utils/                   # ✅ Helper functions
├── api/routes/routes.go         # ✅ Route definitions
└── docs/API.md                 # ✅ Complete documentation









scope global scope || local scope || package scope 
[Golang] 016 - Package Scope
নিচে Go (Golang)–এর Scope, Package, এবং Import system নিয়ে সুন্দর, সহজ বাংলা ডকুমেন্টেশন দিলাম, উদাহরণসহ 👇

📘 Go Language: Scope, Package ও Import — বাংলা গাইড
🔹 Scope কী?
Scope মানে হলো—কোন ভ্যারিয়েবল বা ফাংশন কোডের কোন অংশ থেকে ব্যবহার করা যাবে।
Go–তে মূলত ৩ ধরনের Scope আছে:
Global Scope
Package Scope
Local Scope

1️⃣ Global Scope
Go–তে একদম খাঁটি Global Scope নেই (যেমন C/C++)
তবে package level এ declare করা জিনিসগুলো পুরো package জুড়ে কাজ করে।
package main

var x = 10 // package scope

func main() {
    println(x)
}

👉 x পুরো main package জুড়ে accessible।

2️⃣ Local Scope
ফাংশনের ভেতরে declare করা ভ্যারিয়েবল শুধুমাত্র ওই ফাংশনের ভেতরেই কাজ করে।
func main() {
    y := 20 // local scope
    println(y)
}

❌ অন্য ফাংশন থেকে y access করা যাবে না।

3️⃣ Package Scope (খুব গুরুত্বপূর্ণ ⭐)
একই package–এর ভেতরে থাকা সব .go ফাইল একে অপরের ভ্যারিয়েবল ও ফাংশন ব্যবহার করতে পারে।
📂 Example Folder Structure
project/
 ├─ main.go
 ├─ add.go

main.go
package main

func main() {
    add()
}

add.go
package main

func add() {
    println("Hello from add")
}

▶️ Run করার নিয়ম
go run main.go add.go

👉 কারণ Go নিজে নিজে সব ফাইল auto-load করে না।

📦 Custom Package তৈরি করা
Step 1️⃣ Folder Structure
mathlib/
 ├─ go.mod
 ├─ mathlib.go

Step 2️⃣ go.mod
go mod init example.com/mathlib


Step 3️⃣ mathlib.go
package mathlib

func Add(a int, b int) int {
    return a + b
}

⚠️ খেয়াল করো:
ফাংশনের নাম Capital (Add) দিয়ে শুরু
➡️ কারণ Go–তে:
🔑 Export Rule
নাম
Access
Capital letter
অন্য package থেকে ব্যবহার করা যাবে
small letter
শুধু একই package–এ

❌ add() → বাইরে থেকে পাওয়া যাবে না
✅ Add() → পাওয়া যাবে

📥 Multiple Import করার সঠিক নিয়ম
❌ ভুল:
import "fmt"
import "example.com/mathlib"

✅ সঠিক:
import (
    "fmt"
    "example.com/mathlib"
)


Example: main.go
package main

import (
    "fmt"
    "example.com/mathlib"
)

func main() {
    result := mathlib.Add(5, 3)
    fmt.Println(result)
}


🧠 সংক্ষেপে মনে রাখার ট্রিক
🟢 Same package = সব ফাইল বন্ধু
🔴 Capital letter না হলে বাইরে যাবে না
📦 Custom package = folder name = package name
▶️ Multiple file run করতে হলে সব ফাইলের নাম দিতে হবে
📥 Multiple import = parentheses ব্যবহার করো

চাও তো আমি এটা PDF নোট, cheat sheet, বা real project example বানিয়ে দিতে পারি 😊




// package main

// import "fmt"

// func main() {

// 	a:="42.3" // string type
// 	b:= 3.14 // float64 type
// 	c:= 100 // integer type
// 	d:= true // boolean type
// 	man:= "John"

// 	// Type-specific operations
// 	a = a + " is a string" // string concatenation
// 	// a = a + 10 // invalid operation: mismatched types string and int
// 	// a = 50 // invalid operation: mismatched types string and int

// 	d = !d // negation operator
// 	// d = "hello" // invalid operation: mismatched types string and bool

// 	const p = 10
// 	// p = 20 // invalid operation: cannot assign to p (constant value)
	



// 	fmt.Println("Hello, World!" + fmt.Sprintf(" %t", d)) // true type bool
// 	fmt.Println("Hello, World!" + fmt.Sprintf(" %d", c)) // 100 type int
// 	fmt.Println("Hello, World!" + fmt.Sprintf(" %f", b)) // 3.140000 type float64
// 	fmt.Println("Hello, World!" + fmt.Sprintf(" %s", a)) // 42.3 type string


// 	if (b < 22 ) {
// 		println("b is less than 22"); // here this is true so this block will execute others
// 	}else if (b == 22 || man == "John") {   //logical OR operator if either condition is true 
// 		println("b is equal to 22 or man is John");
// 	}else{
// 		println("b is greater than 22");
// 	}

// 	fmt.Println(man);
// }














Authentication System Features:
New Files Created:
auth.go - Registration, login, JWT token generation
middleware.go - JWT authentication middleware
Updated models.go - Added User struct with password hashing
Updated database.go - Added users collection
Updated routes.go - Added auth routes and protected endpoints
Updated handlers.go - Added user ownership checks
🚀 API Endpoints:
Authentication:
POST /auth/register - Register new user
POST /auth/login - Login user
Notes (Public Access):
GET /notes - View all notes (public)
GET /notes/{id} - View specific note (public)
Notes (Protected - Require JWT):
POST /notes - Create note (authenticated users only)
PUT /notes/{id} - Update note (owner only)
DELETE /notes/{id} - Delete note (owner only)
Health Check:
GET / - API status
📦 Required Packages:
You need to install these packages:

bash
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
🔑 Usage Example:
1. Register:

bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password123"}'
2. Login:

bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password123"}'
3. Create Note (with JWT):

bash
curl -X POST http://localhost:8080/notes \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"title": "My Note", "content": "Note content"}'
The system now has complete user authentication with JWT tokens, password hashing, and proper authorization!