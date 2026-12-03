# Contributing to VeriDisk

Thanks for helping! Issues and pull requests in English or German are welcome.

## Reporting bugs and fake drives

Open an [issue](https://github.com/IT-EXPRESS-Bayern/veridisk/issues/new/choose)
and include:

- operating system and version
- VeriDisk version (`veridisk version` or the window title)
- the drive (brand, advertised size, USB or card reader) and the output of
  `veridisk list`
- the full result text

Never attach data from your disks, only VeriDisk's output.

## Development

```sh
git clone https://github.com/IT-EXPRESS-Bayern/veridisk
cd veridisk
go build -o veridisk .                  # GUI, needs a C compiler
CGO_ENABLED=0 go build -tags nogui .    # command line only
```

Layout:

| Path | Purpose |
|---|---|
| `internal/disk` | disk enumeration and unbuffered I/O, one file per OS |
| `internal/check` | capacity test and benchmark |
| `internal/smart` | smartctl integration |
| `gui.go`, `cli.go` | user interfaces |
| `i18n.go` | translations |
| `packaging/` | installer scripts |

## Pull requests

- Keep them focused; one change per pull request.
- Run `gofmt` and make sure `go vet` passes for all platforms:
  ```sh
  for os in linux windows darwin; do GOOS=$os CGO_ENABLED=0 go vet -tags nogui ./...; done
  ```
- Code that writes to disks needs extra care. Describe how you tried it, and
  use a spare drive for anything destructive.
- New user-facing text goes through `T()` with a German entry in `i18n.go`.

By contributing you agree that your work is licensed under GPL-3.0.
