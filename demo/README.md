# go-niimbot demo

Interactive CLI demo to scan Bluetooth devices, choose a printer, and print a sample label.

## Run

```bash
cd go-niimbot
go run ./demo
```

## Exact flow

1. Scan nearby Bluetooth devices.
2. Show a numbered list in the format `[index] name | Address (MAC/UUID)` (Niimbot candidates are marked).
3. If no devices are found, prompt: `R` to retry scan or `Q` to quit.
4. Select a device by index.
5. Confirm printing with `s` or `n`.
6. Print a label with two centered lines:
   - `go-niimbot`
   - current local datetime in `DD/MM/YYYY HH:mm`
   - image dimensions derived from label size constants in `main.go` (`mm` -> `px` at `203dpi` with rounding)

## Label size configuration

- Set `labelWidthMM` and `labelHeightMM` constants in `demo/main.go`.
- Pixel size is always derived from `mm` using `round(mm / 25.4 * 203)`.
- The generated image is passed directly to `client.PrintImage`.
- If the computed width is not divisible by 8, the encoder proportionally downscales it to the nearest lower multiple of 8 before sending it to the printer.

## Troubleshooting

- Grant Bluetooth permission to the terminal/editor process running the demo.
- Keep the printer powered on and advertising during scan.
- On macOS, the Bluetooth stack may expose peripheral addresses as UUIDs instead of classic MAC notation.
- Scanned identifiers are parsed into a typed address model (`MAC` or canonical `UUID`).
- Invalid identifiers are skipped and do not appear in the selection list.
- UUID addresses must be canonical (lowercase with hyphens), for example: `0cba2dd2-4212-c210-9e05-7a96a22967a7`.
- If no devices appear, use `R` to retry.
- If selection fails, re-run the scan and choose a valid index from the displayed list.