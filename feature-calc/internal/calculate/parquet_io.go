package calculate

import (
	"fmt"

	"github.com/parquet-go/parquet-go"

	"github.com/dcm/heimdall/feature-calc/internal/extbar"
)

// buildSchema returns a runtime parquet schema that contains every
// ExtendedBar column plus one Double leaf per name in indicatorCols.
// Column order is alphabetical (Group is a map; parquet-go sorts its
// fields). Consumers must look columns up by name, not position.
//
// Returns an error if an indicator output column name collides with
// any ExtendedBar column.
func buildSchema(indicatorCols []string) (*parquet.Schema, error) {
	base := parquet.SchemaOf(extbar.ExtendedBar{})
	g := parquet.Group{}
	for _, f := range base.Fields() {
		g[f.Name()] = f
	}
	for _, c := range indicatorCols {
		if _, exists := g[c]; exists {
			return nil, fmt.Errorf("indicator output column %q collides with an existing column", c)
		}
		g[c] = parquet.Leaf(parquet.DoubleType)
	}
	return parquet.NewSchema("FeatureBar", g), nil
}
