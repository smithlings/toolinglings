package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Main("11_green_tests", check) }

// What we put in place of the learner's program, one change at a time.
const (
	atOnce   = "\t\tstore.put(a, second);\n\t\tstore.put(b, first);\n"
	inTurn   = "\t\tstore.remove(a);\n\t\tstore.remove(b);\n\t\tstore.put(a, second);\n\t\tstore.put(b, first);\n"
	other    = "\t\tstore.remove(b);\n\t\tstore.put(b, first);\n\t\tstore.remove(a);\n\t\tstore.put(a, second);\n"
	oneLost  = "\t\tstore.remove(a);\n\t\tstore.remove(b);\n\t\tstore.put(a, second);\n"
	tooShort = "n < SEATS_IN_A_ROW"
	whole    = "n <= SEATS_IN_A_ROW"
)

const probe = `import { nextFree, swap } from "./seats.ts";
import { openStore } from "./store.ts";
const store = openStore(":memory:");
for (let n = 1; n < 8; n++) store.put("A" + n, "guest " + n);
let said = "";
try { swap(store, "A1", "A2"); } catch (err) { said = " and the error " + err.message; }
console.log("swap: " + store.who("A1") + ", " + store.who("A2") + said);
console.log("free: " + nextFree(store, "A"));
let puts = 0;
const failing = { ...store, put(seat, name) {
	if (++puts === 2) throw new Error("the disk is full");
	store.put(seat, name);
} };
try { swap(failing, "A3", "A4"); } catch {}
console.log("stopped: " + store.who("A3") + ", " + store.who("A4"));
store.put("A8", "guest 8");
console.log("full: " + nextFree(store, "A"));
`

func check(c *kit.C) {
	c.Need("node")
	practice := filepath.Join(c.Unit, "practice")
	c.Must(read(c, filepath.Join(c.Dir, "store.ts")) == read(c, filepath.Join(practice, "store.ts")),
		"store.ts is as it was")

	dir := c.Copy()
	c.Fail(os.WriteFile(filepath.Join(dir, "probe.mjs"), []byte(probe), 0o644))
	r := c.Run(dir, "node", "probe.mjs")
	c.Expect(strings.Contains(r.Out, "swap: guest 2, guest 1\n"), "guest 1 and guest 2 change places in the real table", r.Out)
	c.Expect(strings.Contains(r.Out, "stopped: guest 3, guest 4\n"), "when a swap fails in the middle, both guests keep their seats", r.Out)
	c.Expect(strings.Contains(r.Out, "free: A8\n"), "A8 is the free seat when A1 to A7 are taken", r.Out)
	c.Expect(strings.Contains(r.Out, "full: undefined\n"), "a full row has no free seat", r.Out)
	r = c.Run(c.Copy(), "node", "--test")
	c.Must(r.Code == 0, "your tests pass on your program", r.Out)

	// The learner's tests on our program.
	try := func(file, old, new string) kit.Result {
		dir := c.Copy()
		seats := read(c, filepath.Join(practice, "seats.ts"))
		seats = replace(c, replace(c, seats, atOnce, inTurn), tooShort, whole)
		c.Fail(os.WriteFile(filepath.Join(dir, "seats.ts"), []byte(seats), 0o644))
		if file != "" {
			path := filepath.Join(dir, file)
			c.Fail(os.WriteFile(path, []byte(replace(c, read(c, path), old, new)), 0o644))
		}
		return c.Run(dir, "node", "--test")
	}
	r = try("", "", "")
	c.Must(r.Code == 0, "your tests pass on our program, which is correct too", r.Out)
	r = try("seats.ts", inTurn, other)
	c.Expect(r.Code == 0, "your tests pass on a swap that does the same in another order", r.Out)
	for _, bad := range [][4]string{
		{"seats.ts", inTurn, atOnce, "a swap that the real table refuses"},
		{"seats.ts", inTurn, oneLost, "a swap that loses one of the two guests"},
		{"seats.ts", whole, tooShort, "a search that never offers the last seat"},
		{"seats.ts", `seat.startsWith("A") || `, "", "a wrong price in row A"},
		{"seats.ts", `|| seat.startsWith("B")`, "", "a wrong price in row B"},
		{"store.ts", "DELETE FROM seats WHERE seat = ?", "DELETE FROM seats WHERE name = ?", "a table that does not remove a guest"},
	} {
		r = try(bad[0], bad[1], bad[2])
		c.Expect(r.Code != 0, "your tests notice "+bad[3], "all of them were green")
	}
}

func read(c *kit.C, file string) string {
	data, err := os.ReadFile(file)
	c.Fail(err)
	return string(data)
}

func replace(c *kit.C, text, old, new string) string {
	if !strings.Contains(text, old) {
		c.Fail(fmt.Errorf("%q is not in the practice files", old))
	}
	return strings.Replace(text, old, new, 1)
}
