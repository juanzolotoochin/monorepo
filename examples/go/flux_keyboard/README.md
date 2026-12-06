# Flux Keyboard Go demo

This example uses [`salsa/go/flux`](../../../salsa/go/flux) to create the persistent graph tile that displays on the keyboard. Polymath must be running with its API enabled in **Settings > API**.

```sh
bazel run //examples/go/flux_keyboard:flux_keyboard -- -register
export FLUX_API_KEY='approved-key-from-Polymath'
bazel run //examples/go/flux_keyboard:flux_keyboard
```

Registration is needed only if you do not already have an API key. The create command prints the new tile ID. It places a graph at top bar index 0 and saves it. To update that graph later without creating another tile:

```sh
bazel run //examples/go/flux_keyboard:flux_keyboard -- -tile-id 'printed-id' -value 75
```

The `-slot` flag chooses a top bar index from 0 to 3 when creating a tile. Creating a tile changes that position on the keyboard. The API can prompt for permission in Polymath. Set `-config` if Polymath stores `keys.json` outside its standard location.
