// This program makes the history of the unit's practice repository. It does
// not give the answer away, and you do not have to read it.
package main

import "github.com/smithlings/toolinglings/internal/kit"

const hook = "#!/bin/sh\nexec ./scripts/check-message \"$1\"\n"

func main() {
	kit.Build(func(r *kit.Repo) {
		r.Write("labels.ini", "name = Hill Farm\nprinter = Counter\n")
		r.Commit("Karel", "2026-09-01", "feat: Print the name of the shop on each label")
		r.Git("tag", "v2.3.0")
		r.Write("sheet.txt", "two labels side by side\n")
		r.Commit("Ines", "2026-09-08", "feat: Print two labels side by side")
		r.Write("libraries.txt", "pdf 4.1\n")
		r.Commit("Karel", "2026-09-15", "chore: Update the PDF library to 4.1")
		r.Git("mv", "labels.ini", "labels.toml")
		r.Write("labels.toml", "name = \"Hill Farm\"\nprinter = \"Counter\"\n")
		r.Commit("Karel", "2026-09-22", "chore!: Read labels.toml instead of labels.ini\n\nThe old file is not looked at any more, and nothing says so.")
		r.Write("weight.txt", "0.125 kg is 0.13 kg\n")
		r.Commit("Ines", "2026-09-24", "fix(weight): Round 0.125 kg up")
		r.Write("build.txt", "two machines\n")
		r.Commit("Karel", "2026-10-01", "ci: Build on two machines")
		r.Git("tag", "v2.4.0")
		r.Script(".git/hooks/commit-msg", hook) // Git looks for it here, and it is in no commit
	})
}
