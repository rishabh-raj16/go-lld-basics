# Structs & Objects

Covers: theory sections 1, 2, 6 (see [00-oop-theory](../00-oop-theory/)).

## What it is
- **Class (OOP)** = blueprint. **Object** = one real thing built from it.
- Go has no `class`. A **struct** is the blueprint (a named group of fields); a **value** of that struct is the object.
- My example: `Player` struct with `Name`, `JerseyNo`, `Run`, `state`, `Score`.

## Ways to create an object
| Way | Example | Gives |
|---|---|---|
| Zero value | `var p3 Player` | value, all fields default (`""`, `0`, `false`, `[0 0 0]`) |
| Literal with field names | `Player{Name: "rahul", Run: 100}` | value (field order doesn't matter, so prefer this) |
| Pointer literal | `&Player{Name: "raj"}` | pointer `*Player` |
| `new` | `new(Player)` | pointer to a zero-value Player |
| Constructor | `NewPlayer(...)` | `(*Player, error)` |

## Why it matters in LLD
- Every entity in a design (User, Order, ParkingSpot...) starts as a struct.
- A constructor is where I protect the object's rules: an object should never exist in an invalid state.
- Knowing copy vs share decides whether a change in one place affects the object everywhere else.

## Key points / gotchas
- **Zero value:** a struct is never "uninitialized". Unset fields get their type's default.
- **Value copy:** `p5 := rahul` copies all fields. Changing `p5` does NOT change `rahul`.
- **Pointer copy:** `p4 := raj` (raj is `*Player`) copies only the address. `p4` and `raj` are the SAME object, so changing `p4.Run` changed `raj.Run` too.
- **Comparing:**
  | Expression | Compares | Result in my code |
  |---|---|---|
  | `p4 == raj` | addresses, same object | true |
  | `a == b` | addresses, two separate objects | false |
  | `*a == *b` | field values (`*` dereferences) | true |
  | `p5 == rahul` | field values, some changed | false |
- Go has no "hashcode" like Java. Pointer `==` is just "same memory address?".
- **Slices can't use `==`.** A slice is a header (pointer, len, cap) to data stored elsewhere, so "equal" is ambiguous (same array? same elements?). Go makes it a compile error. Only `s == nil` is allowed. Same for **maps** and **functions**.
- One non-comparable field makes the **whole struct** non-comparable: `struct containing []int cannot be compared`.
- **Arrays** (`[3]int`) ARE comparable: fixed size, no hidden pointer.
- Non-comparable structs can't be **map keys**.
- To compare slices: `slices.Equal`, my own `Equal` method (I decide what "equal" means, e.g. same JerseyNo), or `reflect.DeepEqual` (mostly in tests).
- Trade-off I hit: `[3]int` made Player comparable but fixed it to exactly 3 scores. Real design: keep the slice and write an `Equal` method.

## Constructor pattern
- Go has no constructors. Convention: a plain function `NewXxx(...)` returning `(*Xxx, error)`.
- Validate inputs and return an error instead of building a bad object.
- Caller must check `err` and `return`/stop. On error the object is `nil`, so don't use it.
- Bug I made: I accepted `state` as a parameter but forgot to set it in the returned struct, so it was silently dropped. Check every parameter gets used.

## Function vs method
- `func NewPlayer(...)` is a **function**: belongs to the package, called on its own. Works like a constructor / static method.
- `func (p *Player) X()` is a **method**: `(p *Player)` is the receiver, so it needs an existing Player (`p.X()`).
- A method can't properly be a constructor: you'd need a Player to create a Player.
- An `Init` method on an empty object is possible, but the object is half-built in between. `NewXxx` is the Go way.
- More in [02-methods-receivers](../02-methods-receivers/).

## Run
```
go run ./01-struct-object
```
