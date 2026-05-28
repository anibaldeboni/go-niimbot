# go-niimbot

Standalone Go module for Niimbot D110-compatible printer communication.

## Acknowledgement

This project used AI to convert the python script from [niimbot-d110-api](https://github.com/datumbrain/niimbot-d110-api/tree/master/niimprint/niimprint). Thanks to the authors [Faizan Khalid](https://github.com/IamFaizanKhalid) and [Usman Tahir](https://github.com/UsmanT2000)

## Platform prerequisites

- macOS: grant Bluetooth permission to the terminal or editor process running the code and tests.
- Linux: install and run the BlueZ stack, and ensure the current user can access the Bluetooth adapter.
- Real-device smoke tests are opt-in and excluded from the default unit suite.

## Development commands

- `go test ./...`
- `go test -tags=integration ./transport/bluetooth -run TestDialSmoke`

## Demo app

Run the interactive scan-and-print demo from the module root:

- `cd go-niimbot`
- `go run ./demo`

The demo scans nearby devices, lists `name | Address (MAC/UUID)`, supports `R`/`Q` on empty scan,
accepts selection by index, asks for `s`/`n` confirmation, and prints two centered
lines (`go-niimbot` and current local datetime in `DD/MM/YYYY HH:mm`).

Note: on macOS, discovery may return UUID-form addresses instead of classic MAC notation.

For detailed flow and troubleshooting, see `demo/README.md`.

## Public API target

- `client.New(config)`
- `client.NewWithDialer(config, dialer)`
- `(*client.Client).Open(ctx, address)`
- `(*client.Client).PrintImage(ctx, opts)`
- `encoding.EncodeImage(img)`

## Image encoding

`encoding.EncodeImage` now returns an `encoding.EncodedImage` value with the raster lines and the effective dimensions used for printing:

```go
encoded, err := encoding.EncodeImage(img)
if err != nil {
	// handle validation error
}

_ = encoded.Width
_ = encoded.Height
_ = encoded.Lines
```

The printable area is derived from the input image instead of a fixed library width.

- If the image width is already divisible by 8, it is encoded as-is.
- If the image width is not divisible by 8, it is proportionally downscaled to the nearest lower multiple of 8 before rasterization.
- Images narrower than 8 pixels are rejected.

`(*client.Client).PrintImage` uses those effective dimensions automatically when sending `SetDimension`, so callers only need to provide the label image in `client.PrintOptions.Image`.

## Address model (breaking change)

`(*client.Client).Open` and `client.PrintOptions.Address` now require `transport.Address` instead of raw string.

```go
addr, err := transport.ParseAddress("AA:BB:CC:DD:EE:FF")
if err != nil {
	// handle validation error
}

// On macOS, discovery may expose UUID identifiers.
uuidAddr, err := transport.ParseAddress("0cba2dd2-4212-c210-9e05-7a96a22967a7")
if err != nil {
	// handle validation error
}
_ = addr
_ = uuidAddr
```

UUID input must be canonical (lowercase with hyphens). Non-canonical UUID forms are rejected.

Implementation order for this plan:

1. Public types and defaults
2. Packet protocol
3. Image encoding
4. Session parity commands
5. Task-oriented print workflow
6. Bluetooth transport and smoke tests