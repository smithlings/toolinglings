cd ferry
sed 's/"private": true,/&\n  "engines": { "node": ">=22" },/' package.json > p.tmp && mv p.tmp package.json
echo 'engine-strict=true' >> .npmrc
printf 'node_modules/\npackage-lock.json\n' > .gitignore
git add --all
git commit --quiet --message "Works on a new computer, too"
