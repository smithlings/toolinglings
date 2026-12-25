# The new names come first, in two commits, and the repair last.
git switch --quiet --create split main
git rm --quiet -r docs && git checkout cleanup -- docs README.md
sed "s/to 15/to 14/" docs/children.md > d.out && mv d.out docs/children.md
git add --all && git commit --quiet --message "Say child in the texts"
git checkout cleanup -- .
sed s/15/14/ prices.txt > p.out && mv p.out prices.txt
sed "s/to 15/to 14/" docs/children.md > d.out && mv d.out docs/children.md
git add --all && git commit --quiet --message "Say child in the program"
git checkout cleanup -- .
git commit --quiet --message "Children of 15 pay the price for children"
# A rebase of the colleague's commit in place of a merge.
git switch --quiet --create both split
git cherry-pick wednesday || true
sed -e "/^[<=>]\{7\}/d" -e "/^kid_[fu]/d" -e "/^kid /d" -e s/kid_/child_/ prices.txt > p.out && mv p.out prices.txt
sed -e "/^[<=>]\{7\}/d" -e "/return prices\[.child.\]/d" -e "/isKid/d" -e s/kidPrice/childPrice/ main.go > m.out && mv m.out main.go
sed s/kid/child/g days.go > d.out && mv d.out days.go
sed "s/kids/children/" docs/children.md > c.out && mv c.out docs/children.md
git add --all && git commit --quiet --message "Bring in the cheap Wednesday"
