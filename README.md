# SeedFinder

Go-утилита для рекурсивного поиска BIP-39 seed phrase в локальных файлах.

Полная документация и гайд по сборке на Windows: [seedfinder/README.md](seedfinder/README.md)

## Быстрый старт

```bash
cd seedfinder
go build -o seedfinder ./cmd/seedfinder/
./seedfinder -path /path/to/scan -verbose
```

Результаты: `results/seeds.txt` и `results/seeds_full.txt`
