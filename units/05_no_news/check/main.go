// Command check gives the learner's nightly.sh good shops and bad ones, and
// shops in which it cannot do its work.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Main("05_no_news", check) }

const pages, prices = 7, 13

func check(c *kit.C) {
	script, err := os.ReadFile(filepath.Join(c.Dir, "nightly.sh"))
	if !errors.Is(err, os.ErrNotExist) {
		c.Fail(err)
	}
	c.Must(err == nil, "there is a file nightly.sh")
	tool, err := os.ReadFile(filepath.Join(c.Unit, "practice", "prices.sh"))
	c.Fail(err)

	// try changes a good shop and runs nightly.sh on it.
	try := func(change func(s shop), args ...string) kit.Result {
		s := shop{c, c.Temp()}
		s.write("nightly.sh", string(script))
		s.write("prices.sh", string(tool))
		s.write("shop/prices.txt", strings.Repeat("cup 4.50\n", prices))
		for i := range pages - 1 {
			s.write(fmt.Sprintf("shop/site/page-%c.html", 'a'+i), "<p>Write to shop@museum.example</p>\n")
		}
		s.write("shop/site/old/way.html", "<p>Tram three</p>\n")
		if change != nil {
			change(s)
		}
		shell := "sh"
		if first, _, _ := strings.Cut(string(script), "\n"); strings.HasPrefix(first, "#!") && strings.Contains(first, "bash") {
			shell = "bash"
		}
		if args == nil {
			args = []string{"shop"}
		}
		return c.Run(s.dir, shell, append([]string{"nightly.sh"}, args...)...)
	}

	r := try(nil)
	seen := func(r kit.Result) string { return fmt.Sprintf("code %d, it said:\n%s", r.Code, r.Out) }
	c.Expect(r.Code == 0, "a good shop: the code is 0", seen(r))
	c.Expect(number(r.Out, pages) && number(r.Out, prices),
		fmt.Sprintf("a good shop with %d pages and %d prices: it says both numbers", pages, prices), seen(r))

	bad := func(what string, change func(s shop), args ...string) {
		r := try(change, args...)
		c.Expect(r.Code != 0 && strings.TrimSpace(r.Out) != "", what+": the code is not 0, and it says something", seen(r))
	}
	bad("the test address is in a page", func(s shop) { s.write("shop/site/page-c.html", "<p>test@shop.example</p>\n") })
	bad("the test address is in a page in a folder below", func(s shop) { s.write("shop/site/old/way.html", "<p>test@shop.example</p>\n") })
	bad("one price is 12.5", func(s shop) { s.write("shop/prices.txt", "cup 4.50\nposter 12.5\n") })

	bad("the folder site has another name now", func(s shop) { s.rename("shop/site", "shop/pages") })
	bad("the folder site is empty", func(s shop) { s.remove("shop/site"); s.folder("shop/site") })
	if canHide() {
		bad("a page cannot be read", func(s shop) { s.c.Fail(os.Chmod(s.path("shop/site/page-c.html"), 0)) })
	}
	if runtime.GOOS == "windows" {
		fmt.Fprintln(c.Out, "not tried on Windows: a page that cannot be read")
	}
	bad("prices.txt is missing", func(s shop) { s.remove("shop/prices.txt") })
	bad("prices.txt is empty", func(s shop) { s.write("shop/prices.txt", "") })
	bad("prices.sh is missing", func(s shop) { s.remove("prices.sh") })
	bad("prices.sh breaks off with code 3", func(s shop) { s.write("prices.sh", "echo '13 prices, 0 wrong'\nexit 3\n") })
	bad("the folder of the shop does not exist", nil, "shopp")
}

// canHide says whether a file can be made unreadable. It cannot for root, and
// not in this way on Windows.
func canHide() bool { return runtime.GOOS != "windows" && os.Geteuid() != 0 }

func number(text string, n int) bool {
	return regexp.MustCompile(fmt.Sprintf(`\b%d\b`, n)).MatchString(text)
}

type shop struct {
	c   *kit.C
	dir string
}

func (s shop) path(name string) string { return filepath.Join(s.dir, filepath.FromSlash(name)) }

func (s shop) folder(name string) { s.c.Fail(os.MkdirAll(s.path(name), 0o755)) }

func (s shop) write(name, text string) {
	s.c.Fail(os.MkdirAll(filepath.Dir(s.path(name)), 0o755))
	s.c.Fail(os.WriteFile(s.path(name), []byte(text), 0o755))
}

func (s shop) rename(from, to string) { s.c.Fail(os.Rename(s.path(from), s.path(to))) }

func (s shop) remove(name string) { s.c.Fail(os.RemoveAll(s.path(name))) }
