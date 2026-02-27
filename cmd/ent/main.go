package main

import (
	"fmt"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

func main() {

	target := "./ent"
	target = "./internal/ent"
	schemaPath := target + "/schema"

	fmt.Println("target", target)
	fmt.Println("schemaPath", schemaPath)

	opts := []entc.Option{}
	err := entc.Generate(
		schemaPath,
		&gen.Config{
			Target: target,
			Features: []gen.Feature{
				gen.FeatureNamedEdges,
				gen.FeatureBidiEdgeRefs,
				gen.FeatureModifier,
				gen.FeatureExecQuery,
				gen.FeatureUpsert,
			},
		}, opts...)
	if err != nil {
		fmt.Printf("代码生成错误: %v", err)
		return
	}

	fmt.Println("代码生成成功")
}
