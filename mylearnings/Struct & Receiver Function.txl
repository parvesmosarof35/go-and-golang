নিশ্চয়ই 😊
চল **Go (Golang)**-এর **struct** আর **receiver function (method)** খুব সহজ ভাষায়, বাংলায় বুঝি।

---

## 1️⃣ Struct কী? (Go struct)

**Struct** হলো Go-তে নিজের মতো করে ডাটা টাইপ বানানোর উপায়।
একটা জিনিসের সাথে সম্পর্কিত একাধিক ডাটা একসাথে রাখার জন্য struct ব্যবহার করা হয়।

### উদাহরণ:

ধরা যাক আমরা একজন **Student**-এর তথ্য রাখতে চাই।

```go
type Student struct {
    Name  string
    Age   int
    Grade string
}
```

এখানে,

* `Student` → struct নাম
* `Name`, `Age`, `Grade` → fields (মেম্বার)

### Struct ব্যবহার করা:

```go
func main() {
    s1 := Student{
        Name:  "Rahim",
        Age:   20,
        Grade: "A",
    }

    fmt.Println(s1.Name)  // Rahim
}
```

👉 **সহজ কথা:**
Struct = একাধিক related data একসাথে রাখার বাক্স 📦

---

## 2️⃣ Receiver Function (Method) কী?

Go-তে **receiver function** মানে হলো
👉 কোনো **struct-এর সাথে যুক্ত function**

অন্যান্য ভাষায় একে **method** বলে।

### Syntax:

```go
func (receiver ReceiverType) functionName() {
    // code
}
```

---

## 3️⃣ Struct + Receiver Function একসাথে

আগের `Student` struct-এর সাথে একটা function যোগ করি।

### উদাহরণ:

```go
type Student struct {
    Name string
    Age  int
}
```

এখন একটি receiver function লিখি:

```go
func (s Student) showInfo() {
    fmt.Println("Name:", s.Name)
    fmt.Println("Age:", s.Age)
}
```

### ব্যবহার:

```go
func main() {
    s1 := Student{
        Name: "Karim",
        Age:  22,
    }

    s1.showInfo()
}
```

🔹 Output:

```
Name: Karim
Age: 22
```

👉 এখানে

* `s Student` → receiver
* `showInfo()` → method
* `s1.showInfo()` → struct থেকে method কল

---

## 4️⃣ Value Receiver vs Pointer Receiver 🔥 (খুব গুরুত্বপূর্ণ)

### ✅ Value Receiver

```go
func (s Student) changeAge() {
    s.Age = 30
}
```

👉 এতে **original struct পরিবর্তন হয় না**

### ✅ Pointer Receiver

```go
func (s *Student) changeAge() {
    s.Age = 30
}
```

👉 এতে **original struct পরিবর্তন হয়**

### উদাহরণ:

```go
func main() {
    s1 := Student{
        Name: "Rahim",
        Age:  20,
    }

    s1.changeAge()
    fmt.Println(s1.Age)
}
```

🔹 Pointer receiver থাকলে output হবে:

```
30
```

🔹 Value receiver হলে output হবে:

```
20
```

---

## 5️⃣ কখন কোনটা ব্যবহার করবো?

✔ **Value Receiver**

* শুধু data read করতে হলে
* ছোট struct হলে

✔ **Pointer Receiver**

* data change করতে হলে
* বড় struct হলে (memory efficient)

---

## 6️⃣ Real-life তুলনা 🧠

* **Struct** → মানুষ (Name, Age)
* **Receiver Function** → মানুষের কাজ (talk(), walk())
* **Pointer Receiver** → সরাসরি মানুষকে বদলানো
* **Value Receiver** → মানুষের কপি নিয়ে কাজ করা

---

যদি চাও আমি

* real project example
* OOP comparison (Java / JS vs Go)
* interface + struct explain
* interview প্রশ্ন

👉 বললেই করি 💙










চল তাহলে **Go (Golang) Struct & Receiver Function** থেকে **interview-এ সবচেয়ে বেশি আসা প্রশ্নগুলো** একদম পরিষ্কারভাবে বাংলায় দেখি 🔥
(Entry → Mid-level dev এর জন্য perfect)

---

## 🔹 Struct সম্পর্কিত Interview প্রশ্ন

### 1️⃣ Struct কী?

**উত্তর:**
Struct হলো Go-তে user-defined data type, যেখানে একাধিক related field একসাথে রাখা যায়।

📌 উদাহরণ:

```go
type User struct {
    Name string
    Age  int
}
```

---

### 2️⃣ Struct কেন ব্যবহার করা হয়?

**উত্তর:**

* Related data group করতে
* Code readable ও maintainable করতে
* OOP-like structure বানাতে

---

### 3️⃣ Struct zero value কী?

**উত্তর:**
Struct তৈরি করলে সব field এর default value থাকে।

```go
var u User
```

| Type   | Zero Value |
| ------ | ---------- |
| string | ""         |
| int    | 0          |
| bool   | false      |

---

### 4️⃣ Anonymous struct কী?

**উত্তর:**
যে struct-এর নাম নেই।

```go
user := struct {
    Name string
    Age  int
}{
    Name: "Rahim",
    Age:  25,
}
```

👉 একবার ব্যবহার হলে useful

---

### 5️⃣ Struct comparison করা যায় কি?

**উত্তর:**
✔ করা যায় **যদি সব field comparable হয়**

```go
type A struct {
    X int
}
```

❌ slice, map থাকলে compare করা যায় না

---

## 🔹 Receiver Function (Method) Interview প্রশ্ন

---

### 6️⃣ Receiver function কী?

**উত্তর:**
Receiver function হলো struct-এর সাথে যুক্ত function।

```go
func (u User) show() {
    fmt.Println(u.Name)
}
```

---

### 7️⃣ Go-তে method কোথায় define করা হয়?

**উত্তর:**
Struct এর বাইরে, কিন্তু receiver হিসেবে struct ব্যবহার করে।

❌ struct এর ভেতরে নয় (Java/C++ এর মতো না)

---

### 8️⃣ Value receiver ও Pointer receiver পার্থক্য কী?

| বিষয়        | Value Receiver | Pointer Receiver |
| ----------- | -------------- | ---------------- |
| Data change | ❌ না           | ✔ হ্যাঁ          |
| Memory      | বেশি           | কম               |
| Use case    | read-only      | modify           |

---

### 9️⃣ Pointer receiver কেন বেশি ব্যবহার হয়?

**উত্তর:**

* Original data modify করা যায়
* Large struct হলে performance ভালো
* Interface implement করার সময় দরকার পড়ে

---

### 🔟 Method call করার সময় `&` দিতে হয়?

**উত্তর:**
❌ না

```go
s.changeAge()
```

Go নিজেই `&s` handle করে নেয়

---

## 🔹 Advanced / Tricky Interview প্রশ্ন 😈

---

### 1️⃣1️⃣ Receiver কি nil হতে পারে?

**উত্তর:**
✔ Pointer receiver nil হতে পারে

```go
func (u *User) show() {
    if u == nil {
        fmt.Println("nil receiver")
    }
}
```

---

### 1️⃣2️⃣ Same struct-এর value & pointer receiver একসাথে রাখা ভালো?

**উত্তর:**
❌ না
👉 confusion তৈরি হয়
👉 best practice: **একটাই ব্যবহার করা**

---

### 1️⃣3️⃣ Method কি interface implement করতে পারে?

**উত্তর:**
✔ হ্যাঁ

```go
type Speaker interface {
    Speak()
}
```

```go
func (u User) Speak() {
    fmt.Println("Hello")
}
```

---

### 1️⃣4️⃣ Struct embedding কী?

**উত্তর:**
এক struct আরেক struct এর ভেতরে বসানো।

```go
type Person struct {
    Name string
}

type Employee struct {
    Person
    Salary int
}
```

👉 Go-তে inheritance এর মতো কাজ করে

---

### 1️⃣5️⃣ Constructor নেই কেন Go-তে?

**উত্তর:**
Go simple রাখতে চায়
👉 তাই factory function ব্যবহার করা হয়

```go
func NewUser(name string) User {
    return User{Name: name}
}
```

---

## 🔹 Quick One-liner Questions (Rapid Fire ⚡)

* Go কি OOP language?
  👉 **Pure OOP না, but OOP concepts support করে**

* Struct pointer দিয়ে access করা যায়?
  👉 ✔ `user.Name`

* Method overloading আছে?
  👉 ❌ নেই

* Method chaining সম্ভব?
  👉 ✔ pointer receiver দিয়ে

---

## 🎯 Interview Tip (BD Job Focus)

👉 তোমাকে যদি প্রশ্ন করে:

> **“Why pointer receiver?”**

Perfect answer:

> “Pointer receiver allows modifying original data, avoids unnecessary copying, and is required when implementing certain interfaces.”

---

চাও তো আমি
✅ **MCQ প্রশ্ন**
✅ **Live coding interview Q&A**
✅ **Java/JS dev → Go interview compare**
✅ **BD company-specific Go questions**

👉 যেটা দরকার বলো, ভাই 💪

