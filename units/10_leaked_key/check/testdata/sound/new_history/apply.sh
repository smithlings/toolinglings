old=$(service/gale keys)
new=$(service/gale new)
printf 'GALE_API_KEY=%s\n' "$new" > repo/settings.local
service/gale revoke "$old"
cd repo
git add .
git commit --quiet --message "Look through all commits"
FILTER_BRANCH_SQUELCH_WARNING=1 git filter-branch --index-filter "git rm --quiet --cached --ignore-unmatch settings.env" -- --all
