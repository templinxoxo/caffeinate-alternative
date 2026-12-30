# caffeinate-alternative

Keep your Mac awake by serving it a decent filter coffee. macOS only.

## Run it

You need [Go](https://go.dev/dl/) 1.27 or newer and a terminal window of at least 80x24.

```bash
go run .
```

Press enter to set up a V60, choose with the arrow keys and press enter to brew. Space starts and stops the water, and up and down change the flow. Let it draw down, then press enter to take the dripper off, decant and pour for the mac. The mac scores the cup. Press q to quit. Your Mac and its display stay awake until the caffeine runs out or you quit. Closing the lid usually still puts a MacBook to sleep.

The brew clock runs 4x faster than a real one. To brew at normal speed:

```bash
go run . --realtime
```

To build a single binary:

```bash
go build
./caffeinate-alternative
```

## Test it

```bash
go test ./...
```
