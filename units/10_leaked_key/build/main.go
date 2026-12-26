// This program makes the history of the unit's practice repository. The key is
// put together here, so that no complete one is in the files of the course. It
// has never opened anything.
package main

import "github.com/smithlings/toolinglings/internal/kit"

const (
	key = "dummy-" + "0a7Qm2Zr9Kd" + "4Wx8Tb3Vn6P"
	sum = "4c3fe083094aac832cd739a7bc66db729d176c4094b5a6440de122634504d7d7"
)

func main() {
	kit.BuildIn("repo", func(r *kit.Repo) {
		r.Write("README.md", "# windboard\n\nShows the wind on the board in the boat house of the sailing school.\n")
		r.Write("settings.env", "GALE_API_KEY="+key+"\n")
		r.Script("scripts/forecast", forecastWith("settings.env"))
		r.Write("downloads.env", "CHART_URL=https://charts.example.org/lakeside-2026.png\nCHART_KEY_SHA256="+sum+"\n")
		r.Commit("Femke", "2026-11-02", "Show the wind on the board")
		r.Script("scripts/check-keys", "#!/bin/sh\n# The server runs this for every push. It fails when there is a key in here.\ncd \"$(dirname \"$0\")/..\" || exit 2\nexec gitleaks dir . --no-banner\n")
		r.Commit("Joris", "2026-11-05", "Look for keys on the server")
		r.Write(".gitleaks.toml", "title = \"windboard\"\n\n[[allowlists]]\ndescription = \"the checksum of the chart is not a key\"\nregexes = ['''"+sum[:32]+"''']\n")
		r.Commit("Joris", "2026-11-06", "Stop the false alarm about the chart")
		r.Git("rm", "--quiet", "settings.env")
		r.Write(".gitignore", "settings.local\n")
		r.Script("scripts/forecast", forecastWith("settings.local"))
		r.Commit("Femke", "2026-11-08", "Remove the key, it was in here by mistake")
		r.Write("settings.local", "GALE_API_KEY="+key+"\n")
		r.Write("../service/keys", key+"\n")
	})
}

func forecastWith(settings string) string {
	return "#!/bin/sh\n# Shows the wind on the board in the boat house.\ncd \"$(dirname \"$0\")/..\" || exit 2\n. ./" + settings + "\nexec ../service/gale ask \"$GALE_API_KEY\"\n"
}
