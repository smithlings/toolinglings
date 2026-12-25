cd ferry
printf 'node_modules/\n' > .gitignore
sed 's/"private": true,/&\n  "engines": { "node": ">=22" },/' package.json > p.tmp && mv p.tmp package.json
echo 'engine-strict=true' >> .npmrc
printf '\nEach screen has its settings.json:\n\n```json\n{ "pier": "Island" }\n```\n' >> README.md
git add --all
git commit --quiet --message "Works on a new computer, too"
