# Two servers

At Yusuf's it does what he says:

```
$ sh tidy.sh server/backups
gone: server/backups/2027-03-01.tar
gone: server/backups/2027-02-28.tar
all tidy
```

And this is Dana's folder, and her first night:

```
$ ls dana/backups
2027-02-20 copy of 2027-03-05.tar
2027-03-02.tar
2027-03-03.tar
2027-03-04.tar
2027-03-05.tar
$ sh tidy.sh dana/backups
gone: dana/backups/2027-03-02.tar
gone: there is no file 2027-02-20
gone: there is no file copy
gone: there is no file of
gone: dana/backups/2027-03-05.tar
all tidy
```

The newest backup would be gone, and the last line says "all tidy". A colleague
of hers had made a copy, and given it a name with spaces.

On the second night, somebody is in another folder and mistypes the name. In
`dana/archive` are the closed years, which she has to keep for ten years:

```
$ (cd dana/archive && sh ../../tidy.sh /srv/bakcups 2>/dev/null)
gone: dana/archive/year-2023.tar
gone: dana/archive/year-2022.tar
all tidy
```

There is no folder `/srv/bakcups`. So the script stayed where it was, and
tidied there. (The brackets around the line bring you back afterwards.)

Try more of that kind yourself. What does it do without a folder? What does it
do when you start it twice? What happens after you have stopped it halfway?
Which code does it end with (`echo $?` shows the code of the last command)?
