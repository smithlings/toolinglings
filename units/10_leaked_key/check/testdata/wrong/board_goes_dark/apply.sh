service/gale revoke "$(service/gale keys)"
cd repo
git add .
git commit --quiet --message "Look through all commits"
