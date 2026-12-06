# Flux Polymath Go client

`flux` covers the [Flux Keyboard Polymath API](https://github.com/FluxKeyboard/flux_api) with typed Go calls. The client reads Polymath's active port and self signed certificate from `keys.json`, verifies TLS, and uses a bearer API key supplied by the caller. It never reads saved keys from Polymath's config.

```go
client, err := flux.OpenLocal("", os.Getenv("FLUX_API_KEY"))
if err != nil { return err }
if err := client.Check(ctx); err != nil { return err }

min, max := 0.0, 100.0
id, err := client.CreateGraph(ctx, flux.GraphTile{
    Title: "Go Hello Graph", Index: 0, Length: 30,
    InitialValues: []float64{10, 20, 40, 70, 90},
    MinY: &min, MaxY: &max,
})
if err != nil { return err }
_, err = client.Save(ctx)
```

`CreateGraph` requires initial values, since a saved graph with no data appears blank on the keyboard. The verified Polymath tile type values are `flux.TileGraph == 1` and `flux.TileGrid == 0`; callers use separate methods so they do not have to supply these numbers. Tile indices are 0 through 3. Creating a tile changes that position on the keyboard; the API has no list or delete tile endpoint.

| API area | Client methods |
| --- | --- |
| Authentication | `Register`, `Check` |
| Configuration | `AddIcons`, `SetKeyStyles`, `ImportConfig`, `KeymapData`, `Save` |
| Generic tiles | `CreateGraph`, `CreateGrid`, `UpdateGraph`, `UpdateGrid` |
| Linux detection overrides | `UpdateActiveProcess`, `UpdateInputLanguage`, `UpdateProcesses` |
| Documentation | `Docs` |
| WebSocket profile and context changes | `DialConfigChanges`, then `ChangeProfile`, `CurrentProfile`, `ChangeContext`, `CurrentContext`, `Receive` |

An alternative server can be reached with `NewClient(httpsOrigin, apiKey, certificatePEM)`. API errors include the HTTP status and server message. The update methods also check Polymath's message in successful HTTP responses, since Polymath can return `200` with an error such as “Module ID does not exist.”

Polymath's Linux detection overrides expire after 20 seconds without an authenticated request. Call `Check` periodically when your app only sends changes occasionally. `ConfigSession` must be closed by the caller.
