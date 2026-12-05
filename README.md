<p align="center"><img src="assets/icon.png" width="96" alt=""></p>

# VeriDisk

[![Build](https://github.com/IT-EXPRESS-Bayern/veridisk/actions/workflows/build.yml/badge.svg)](https://github.com/IT-EXPRESS-Bayern/veridisk/actions/workflows/build.yml)
[![Release](https://img.shields.io/github/v/release/IT-EXPRESS-Bayern/veridisk)](https://github.com/IT-EXPRESS-Bayern/veridisk/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/IT-EXPRESS-Bayern/veridisk/total)](https://github.com/IT-EXPRESS-Bayern/veridisk/releases)
[![License: GPL-3.0](https://img.shields.io/github/license/IT-EXPRESS-Bayern/veridisk)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/IT-EXPRESS-Bayern/veridisk)](go.mod)
![Platforms](https://img.shields.io/badge/platform-Windows%207--11%20%7C%20macOS%20%7C%20Linux-blue)
[![Contributions welcome](https://img.shields.io/badge/contributions-welcome-brightgreen)](CONTRIBUTING.md)

VeriDisk checks whether a drive really holds what it claims. It detects fake
USB sticks, memory cards and SSDs, shows SMART health data and measures read
and write speed. It runs on Windows 7 to 11, macOS and Linux, with a
graphical interface and a command line.

*Deutsch: VeriDisk prüft, ob ein Datenträger wirklich so groß ist wie
angegeben, zeigt SMART-Gesundheitswerte und misst die Geschwindigkeit. Die
Oberfläche erscheint automatisch auf Deutsch, wenn das System Deutsch
eingestellt hat.*

<p align="center">
  <img src="assets/screenshots/main.png" width="49%" alt="VeriDisk showing a fake USB stick">
  <img src="assets/screenshots/dark.png" width="49%" alt="VeriDisk health check in dark mode">
</p>

## Features

- **Capacity test, free space.** Fills the free space with test files, reads
  them back and deletes them. Existing files stay untouched.
- **Capacity test, whole disk.** Writes and verifies every block, then creates
  a fresh exFAT partition. On a fake drive the partition is limited to the
  area that actually stores data, so the drive becomes safe to use.
  **This erases everything on the disk.**
- **Health.** SMART status, temperature, power-on hours, wear and the full
  attribute table, read through `smartctl`.
- **Benchmark.** Sequential 1 MiB and random 4 KiB reads and writes, single
  and multi-threaded, with incompressible data.
- **Clear results.** Every test ends with a plain verdict (genuine, fake,
  healthy, worn), key figures and charts. Results can be copied or saved as
  a text file. Drives that are plugged in appear automatically, and the
  destructive test only starts after typing a confirmation word. Light and
  dark mode follow the system.

The test pattern is unique for every 8-byte position, so drives that silently
drop writes and drives that wrap addresses around are both caught. All test
I/O bypasses the operating system cache.

## Download

Installers are attached to each [release](https://github.com/IT-EXPRESS-Bayern/veridisk/releases):

| System | File | Notes |
|---|---|---|
| Windows 7 SP1 to 11 (64-bit) | `VeriDisk-*-windows-x64-setup.exe` | includes smartctl; asks for administrator rights on start |
| macOS 11 or later | `VeriDisk-*-macos-arm64.dmg`, `...-x86_64.dmg` | includes smartctl; not notarized, open with right click > Open the first time |
| Debian, Ubuntu | `veridisk_*_amd64.deb` | pulls in smartmontools |
| Other Linux | `VeriDisk-*-linux-x86_64.AppImage` | install `smartmontools` for health data |

## Command line

```
veridisk list                     list disks
veridisk info <device>            disk details and SMART data
veridisk test-free <path>         test the free space of a mounted volume
veridisk test-disk [--yes] <dev>  test the whole disk (erases all data)
veridisk bench <path>             measure read and write speed
```

Add `--json` before the argument for machine-readable output. Examples:

```sh
sudo veridisk test-disk /dev/sdb
veridisk test-free /media/me/STICK
veridisk bench E:\
```

## Safety

- Disks that hold the running system are never offered for capacity tests.
  If VeriDisk cannot tell which disk that is (for example ZFS root), it treats
  every disk as a system disk.
- The whole-disk test asks for confirmation, then re-reads model, serial
  number and size right before erasing and stops if anything changed.
- On macOS all internal disks are treated as system disks.

The whole-disk test is destructive by design. Try it on a spare drive first.

## Platform notes

| | Windows | macOS | Linux |
|---|---|---|---|
| Rights | always runs as administrator | asks for the password per privileged step | asks through polkit (`pkexec`) |
| Raw device | `\\.\PhysicalDriveN` | `/dev/rdiskN` | `/dev/sdX`, `/dev/nvmeXnY`, `/dev/mmcblkX` |
| Reformat | `diskpart` | `diskutil` | `sfdisk` and `mkfs.exfat` (or `mkfs.vfat`) |
| SMART over USB | most SATA bridges | not supported by smartctl | most SATA bridges |

USB sticks and memory cards usually report no SMART data at all; the capacity
test is the way to check them.

## Building

Requires Go 1.20 or later and a C compiler for the graphical interface
([Fyne prerequisites](https://docs.fyne.io/started/)).

```sh
go build -o veridisk .                 # with GUI
CGO_ENABLED=0 go build -tags nogui .   # command line only, no C compiler needed
```

Windows release builds use Go 1.20, the last version that supports Windows 7.
The installers are built by the [workflow](.github/workflows/build.yml) on
every tag; see `packaging/` for the scripts.

## Contributing

VeriDisk gets better with every drive it meets, and you can help:

- **Report fake drives.** Found a fake stick or card? Open an issue with the
  test result, brand and where it was bought.
- **Test on your system.** Feedback from Windows 7, older macOS versions and
  less common Linux distributions is especially valuable.
- **Translate.** All texts live in [`i18n.go`](i18n.go); adding a language is
  a single map.
- **Write code.** Pick an issue labelled
  [`good first issue`](https://github.com/IT-EXPRESS-Bayern/veridisk/labels/good%20first%20issue)
  or [`help wanted`](https://github.com/IT-EXPRESS-Bayern/veridisk/labels/help%20wanted).

See [CONTRIBUTING.md](CONTRIBUTING.md) for the details. If VeriDisk helped
you, a star makes the project easier to find for others.

*Mitmachen ausdrücklich erwünscht: Fehlerberichte, Tests auf eigener
Hardware, Übersetzungen und Code sind willkommen, gern auch auf Deutsch.*

## License

GPL-3.0, see [LICENSE](LICENSE). Bundled third-party software is listed in
[packaging/THIRD_PARTY.md](packaging/THIRD_PARTY.md).
