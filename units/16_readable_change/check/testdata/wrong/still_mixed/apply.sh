git switch --quiet --create split main
git rm --quiet -r docs && git checkout cleanup -- docs README.md
git commit --quiet --message "Clean up the texts"
git checkout cleanup -- .
git commit --quiet --message "Clean up the program"
git switch --quiet --create both split
git merge --quiet wednesday || true
sed -e "/^[<=>]\{7\}/d" -e "/^kid_[fu]/d" -e "/^kid /d" -e s/kid_/child_/ prices.txt > p.out && mv p.out prices.txt
sed -e "/^[<=>]\{7\}/d" -e "/return prices\[.child.\]/d" -e "/isKid/d" -e s/kidPrice/childPrice/ main.go > m.out && mv m.out main.go
sed s/kid/child/g days.go > d.out && mv d.out days.go
sed "s/kids/children/" docs/children.md > c.out && mv c.out docs/children.md
git add --all && git commit --quiet --message "Bring in the cheap Wednesday"
