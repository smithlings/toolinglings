cd ferry
printf "node_modules/\nsettings.json\n" > .gitignore
mv settings.json settings.example.json && cp settings.example.json settings.json
sed "s/\"scripts\": {/&\n    \"preinstall\": \"node src\/needs.js\",/" package.json > p.tmp && mv p.tmp package.json
sed "s/^npm install/nvm use\nnpm ci\ncp settings.example.json settings.json/" README.md > r.tmp && mv r.tmp README.md
git add --all
git commit --quiet --message "Works on a new computer, too"
