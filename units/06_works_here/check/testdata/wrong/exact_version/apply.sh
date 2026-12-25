cd ferry
sed 's/"private": true,/&\n  "engines": { "node": ">=22" },/' package.json > p.tmp && mv p.tmp package.json
echo 'engine-strict=true' >> .npmrc
printf 'node_modules/\n' > .gitignore
sed 's/\^1.2.0/1.2.0/' package.json > p.tmp && mv p.tmp package.json
git add --all
git commit --quiet --message "Works on a new computer, too"
