cd ferry
printf 'node_modules/\n' > .gitignore
echo 24 > .nvmrc
git add --all
git commit --quiet --message "Works on a new computer, too"
