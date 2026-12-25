sed -i.bak 's/^.*Back string.*$/\tBack string `json:"back"`\n\tBackOn string `json:"back_on"`/' types.go
sed -i.bak 's/Back: monday.AddDate(0, 0, loan.Days).Format(time.DateOnly)/Back: monday.AddDate(0, 0, loan.Days).Format(time.DateOnly), BackOn: monday.AddDate(0, 0, loan.Days).Format(time.DateOnly)/' main.go
rm *.bak
go run . describe > openapi.json
