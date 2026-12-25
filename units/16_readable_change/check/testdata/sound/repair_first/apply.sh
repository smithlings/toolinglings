git switch --quiet --create split main
sed s/14/15/ prices.txt > p.out && mv p.out prices.txt
sed "s/to 14/to 15/" docs/kids.md > d.out && mv d.out docs/kids.md
git commit --quiet --all --message "Children of 15 pay the price for children"
git rm --quiet -r . && git checkout cleanup -- .
git commit --quiet --message "Say child and not kid"
git switch --quiet --create both split
git merge --quiet wednesday || true
sed -e "/^[<=>]\{7\}/d" -e "/^kid_[fu]/d" -e "/^kid /d" -e s/kid_/child_/ prices.txt > p.out && mv p.out prices.txt
sed -e "/^[<=>]\{7\}/d" -e "/return prices\[.child.\]/d" -e "/isKid/d" -e s/kidPrice/childPrice/ main.go > m.out && mv m.out main.go
sed s/kid/child/g days.go > d.out && mv d.out days.go
sed "s/kids/children/" docs/children.md > c.out && mv c.out docs/children.md
git add --all && git commit --quiet --message "Bring in the cheap Wednesday"
