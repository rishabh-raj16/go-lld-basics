# Methods & Receivers

Covers: this/self, instance vs static.

## What it is
- A **method** is a function with a **receiver**, the part in brackets before the name:
  `func (p *Player) AddRun(run int)`. Here `p` is the receiver.
- You call it on an object: `p1.AddRun(50)`. Inside, `p` is that object.
- **Receiver = Go's `this` / `self`**, but explicit, and I choose the name.
  Convention: short, from the type name (`p` for Player), same name in every method of the type.

## Why it matters in LLD
- Methods give an object its **behaviour**: data (fields) + actions (methods) = an object.
- Choosing value vs pointer receiver decides whether a method can change the object.
- Methods are how a type satisfies an **interface** (topic 05), e.g. `String()`.

## Value receiver vs pointer receiver
| | `func (p Player) X()` (value) | `func (p *Player) X()` (pointer) |
|---|---|---|
| Method gets | a **copy** of the player | the **address** of the real player |
| Changes inside | lost when the method returns | kept |
| Use when | small, read-only | it modifies the object, or the struct is big |

- In my code `AddRun` (pointer) took TotalRun 30 → 80, then `increaseRun` (value) added 30 to a copy, so it stayed **80**.
- A receiver is just a parameter, and parameters are copied. Same rule as topic 01.
- **Rule:** if any method needs a pointer receiver, make **all** methods of that type pointer receivers (consistency). My `increaseRun` breaks this on purpose, as a wrong example.

## Go adds `&` for me, but not always
- `p.AddRun(20)` on a plain value variable works: Go silently does `(&p).AddRun(20)`.
- It only works if the value is **addressable** (a variable, a struct field).
- A **map value is not addressable**: the map can move values in memory as it grows.
  `playerMap["p1"].AddRun(20)` with `map[string]Player` is a **compile error**.
- Fixes:
  1. copy out → change → **write back**: `p := m["p1"]; p.AddRun(20); m["p1"] = p`
  2. store pointers: `map[string]*Player`
- Without the write-back, my map still printed **80** while my copy had 100. The change was silently lost.

## Map lookup of a missing key
- A missing key does NOT fail. It returns the **zero value** of the value type.
- With `map[string]*Player`, a missing key gives `nil`, so `m["raj"].AddRun(20)` panicked.
- Use the comma-ok form: `p, ok := m["raj"]`, and check `ok` first.

## Nil receiver
- Calling a method on a nil pointer is **allowed**. The call itself doesn't crash.
- The panic happens only when the method **touches a field** (`p.Run`). My stack trace pointed inside `AddRun`, not at the call.
- A method can guard itself: `if p == nil { return }`.

## Instance vs static
| Classic OOP | Go |
|---|---|
| instance field | struct field (one copy per object) |
| instance method | method with a receiver |
| static field | package-level `var` (one copy for the whole program) |
| static method / constructor | plain package function (`NewPlayer`) |

- `playerCount` is NOT a struct field. "How many players exist" is a fact about all players, not one player.
- Declared at package level with `var` (`:=` only works inside functions).
- Increased inside `NewPlayer`, and only after validation passes, so failed creates aren't counted.
- Lowercase (`playerCount`) so other packages can't overwrite it. Expose a read-only function if needed.
- My program created 4 players but the count said **2**: two were made with `&Player{...}` and skipped the constructor. A constructor only protects me if everyone is forced to use it. That's topic 03.

## Equality with a method
- `Score []int` makes `==` impossible (slices can't be compared, topic 01), so I wrote `equalPlayer(other *Player) bool`.
- I decide what "equal" means:
  - **identity equality:** same player? Compare things that never change (ideally an `ID`).
  - **value equality:** same data right now? Compare all fields, including scores.
- Guard against `other == nil`, or it panics.
- `if cond { return true }; return false` can be just `return cond`.

## fmt and `String()`
- If a type has a method `String() string`, `fmt.Println` uses it automatically to print the object.
- This works because of the `fmt.Stringer` interface. Preview of topic 05.

## Other gotchas I hit
- `fmt` writes to **stdout**, `log` writes to **stderr**. In the VS Code console the two streams can appear out of order. Use `fmt` for program output, `log` for logs.
- `log.Fatal` prints and **exits the program immediately**, so later lines never run.
- `x = append(x, ...)`: always append to the slice you assign to. `p4.Score = append(p3.Score, ...)` copied p3's scores into p4 and can make two slices share memory.
- Methods can only be defined on types from the **same package** (not on `int` directly, but on `type Runs int` yes).

## Run
```
go run ./02-methods-receivers
```
