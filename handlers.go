package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	meta "github.com/yuin/goldmark-meta/v2"
	ast "github.com/yuin/goldmark/v2/ast"
	parser "github.com/yuin/goldmark/v2/parser"
)

func GetMetaData() ([]byte, error) {
	//eventually, a nicer method would be where this one function alone will pull everything and give the whole metadata.
	//that way we can just wrap it with the json and get done with it.
	path := "blogs/"
	metadata := make([]Metadata, 0)

	blogFiles, err := os.ReadDir(path)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	parser := parser.New(parser.WithExtensions(meta.NewParser()))

	for _, blogFile := range blogFiles {
		// if the elemetnt is a directory skip it.
		if blogFile.IsDir() || filepath.Ext(blogFile.Name()) != ".md" {
			continue
		}

		// Read and process the blog file.
		content, err := os.ReadFile(filepath.Join(path, blogFile.Name()))
		if err != nil {
			fmt.Println("File Reading Error: ", err)
			return nil, err
		}

		document := parser.Parse(content)

		currentMetadata := document.(*ast.Document).Metadata()

		blogItem := Metadata{
			Title:       currentMetadata["title"].(string),
			Slug:        currentMetadata["slug"].(string),
			Description: currentMetadata["description"].(string),
			Category:    currentMetadata["category"].(string),
			PublishedAt: currentMetadata["publishedAt"].(string),
			ReadingTime: currentMetadata["readingTime"].(int),
		}

		metadata = append(metadata, blogItem)
	}
	data, err := json.MarshalIndent(metadata, "", " ")
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	return data, nil
}
