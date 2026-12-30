# caffeinate-alternative

Keep your Mac awake by serving it a decent filter coffee. macOS only.

## Run it

You need [Go](https://go.dev/dl/) 1.27 or newer and a terminal window of at least 80x24.

```bash
go run .
```

Press space to set up a V60, choose with the arrow keys and press enter to serve. The mac scores the cup. Press q to quit. Your Mac and its display stay awake until the caffeine runs out or you quit. Closing the lid usually still puts a MacBook to sleep.

To build a single binary:

```bash
go build
./caffeinate-alternative
```

## Test it

```bash
go test ./...
```
