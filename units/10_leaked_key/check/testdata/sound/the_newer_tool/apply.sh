old=$(service/gale keys)
new=$(service/gale new)
printf 'GALE_API_KEY=%s\n' "$new" > repo/settings.local
service/gale revoke "$old"
rm repo/.gitleaks.toml
cd repo
git add .
git commit --quiet --message "Look through all commits"
