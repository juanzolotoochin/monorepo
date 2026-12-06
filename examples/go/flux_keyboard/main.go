package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/juanique/monorepo/salsa/go/flux"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "flux demo:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	config := flag.String("config", "", "Polymath keys.json; defaults to its standard location")
	register := flag.Bool("register", false, "request an API key")
	tileID := flag.String("tile-id", "", "update an existing graph instead of creating one")
	slot := flag.Int("slot", 0, "top bar index, 0 through 3")
	title := flag.String("title", "Go Hello Graph", "graph title")
	value := flag.Float64("value", 50, "value for an existing graph")
	flag.Parse()

	client, err := flux.OpenLocal(*config, os.Getenv("FLUX_API_KEY"))
	if err != nil {
		return err
	}
	if *register {
		response, err := client.Register(ctx)
		if err != nil {
			return err
		}
		fmt.Println(response.Message)
		return nil
	}
	if err := client.Check(ctx); err != nil {
		return err
	}
	if *tileID != "" {
		if err := client.UpdateGraph(ctx, flux.GraphUpdate{
			ID: *tileID, CurrentValue: strconv.FormatFloat(*value, 'f', 2, 64),
		}); err != nil {
			return err
		}
		fmt.Printf("Updated graph %s to %.2f\n", *tileID, *value)
		return nil
	}

	min, max := 0.0, 100.0
	id, err := client.CreateGraph(ctx, flux.GraphTile{
		Title: *title, Index: *slot, Length: 30,
		Subtitle: "HELLO", Unit: "%", MinY: &min, MaxY: &max,
		InitialValues: []float64{10, 20, 40, 70, 90, 70, 40, 20, 10},
	})
	if err != nil {
		return err
	}
	if _, err := client.Save(ctx); err != nil {
		return err
	}
	fmt.Println("Saved graph tile:", id)
	return nil
}
