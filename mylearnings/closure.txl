[Golang] 026 - Closure




নিশ্চয়ই 🙂
Golang-এর Closure একদম beginner level এ, সহজ বাংলায় বুঝাই।

Closure কী?
সহজ করে বললে,
Closure = একটা function + তার বাইরের variable মনে রাখা
মানে, একটা function তার বাইরে থাকা variable remember করে রাখে, এমনকি বাইরের function শেষ হয়ে গেলেও।

আগে একটা simple function দেখি
func add(a int, b int) int {
    return a + b
}

এটা শুধু কাজ করে, কিছু মনে রাখে না।

এখন Closure example (একদম easy)
func counter() func() int {
    count := 0

    return func() int {
        count++
        return count
    }
}

এখন ব্যবহার করি:
func main() {
    c := counter()

    fmt.Println(c()) // 1
    fmt.Println(c()) // 2
    fmt.Println(c()) // 3
}


এখানে কী হচ্ছে? (Step by step)
1️⃣ counter() কল হলো
count := 0

2️⃣ counter() একটা function রিটার্ন করছে
func() int {
    count++
    return count
}

👉 এই ভিতরের function-টাই closure

3️⃣ গুরুত্বপূর্ণ জিনিস 🔥
count variable:
ভিতরের function এর বাইরে declare করা
কিন্তু ভিতরের function এটাকে মনে রাখছে
এমনকি counter() শেষ হয়ে গেলেও!

কেন এটাকে Closure বলে?
কারণ,
function টা close করে রাখে তার বাইরের variable গুলোকে
এই লাইনটা মাথায় রাখো:
Closure মানে function যেটা তার বাইরের data ধরে রাখে

আরেকটা real-life example 🧠
ধরো ব্যাংকের account:
func bankAccount(balance int) func(int) int {
    return func(amount int) int {
        balance += amount
        return balance
    }
}

ব্যবহার:
acc := bankAccount(100)

fmt.Println(acc(50))  // 150
fmt.Println(acc(20))  // 170

👉 balance মনে রাখা হচ্ছে → এটাও closure

সংক্ষেপে (Cheat Sheet)
✔ Closure হলো function
✔ বাইরের variable মনে রাখে
✔ Golang-এ খুব common
✔ State রাখতে কাজে লাগে

যদি চাও, আমি এগুলোও বুঝাতে পারি:
❓ Closure vs normal function
❓ Loop এর ভিতরে closure bug
❓ Real project এ কোথায় use হয়
বললেই হবে 😊







চল একদম beginner friendly ভাবে
👉 Closure vs Normal Function তুলনা করি, বাংলায় 🙂

1️⃣ Normal Function কী?
Normal function শুধু input নেয় → কাজ করে → output দেয়
কিছু মনে রাখে না
Example:
func add(a int, b int) int {
    return a + b
}

ব্যবহার:
fmt.Println(add(2, 3)) // 5
fmt.Println(add(2, 3)) // 5

এখানে কী হচ্ছে?
প্রতি বার নতুন করে কাজ
আগের call এর কোনো memory নাই
👉 Stateless (মনে রাখে না)

2️⃣ Closure কী?
Closure হলো function যেটা
👉 তার বাইরের variable মনে রাখে
Example:
func counter() func() int {
    count := 0

    return func() int {
        count++
        return count
    }
}

ব্যবহার:
c := counter()

fmt.Println(c()) // 1
fmt.Println(c()) // 2
fmt.Println(c()) // 3

এখানে কী হচ্ছে?
count বাইরের variable
ভিতরের function এটাকে মনে রাখছে
👉 Stateful (মনে রাখে)

3️⃣ Side by Side তুলনা 🆚
বিষয়
Normal Function
Closure
Memory রাখে?
❌ না
✅ হ্যাঁ
Previous value জানে?
❌ না
✅ হ্যাঁ
State আছে?
❌ Stateless
✅ Stateful
Reusable
✅
✅
Complex logic
❌ কম
✅ বেশি


4️⃣ সহজ উদাহরণ দিয়ে পার্থক্য
❌ Normal Function (মনে রাখে না)
func increment(x int) int {
    x++
    return x
}

fmt.Println(increment(0)) // 1
fmt.Println(increment(0)) // 1


✅ Closure (মনে রাখে)
func incrementer() func() int {
    x := 0
    return func() int {
        x++
        return x
    }
}

inc := incrementer()

fmt.Println(inc()) // 1
fmt.Println(inc()) // 2


5️⃣ কবে কোনটা ব্যবহার করবো?
Normal Function ব্যবহার করো যখন:
✔ Simple calculation
✔ আগের data দরকার নাই
✔ Pure function দরকার

Closure ব্যবহার করো যখন:
✔ State রাখতে হবে
✔ Counter, cache, config দরকার
✔ Factory function দরকার

6️⃣ এক লাইনে মনে রাখো 🧠
Normal function কাজ করে আর ভুলে যায়
Closure কাজ করে আর মনে রাখে

চাও তো পরেরটা বুঝাতে পারি:
⚠️ Closure loop bug (খুব common interview প্রশ্ন)
🔥 Real-life Go project এ closure use
🧪 Memory এ closure কিভাবে থাকে
বললেই হবে 😄

