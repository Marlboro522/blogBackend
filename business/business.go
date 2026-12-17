package business

import (
	"BlogBackend/loggers"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v3/formatters/html"
	highlighting "github.com/yuin/goldmark-highlighting/v3"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"

	meta "github.com/yuin/goldmark-meta/v2"
	ast "github.com/yuin/goldmark/v2/ast"
	parser "github.com/yuin/goldmark/v2/parser"

	stdhtml "html"
)

type languagePreWrapper struct {
	language string
}

func (p languagePreWrapper) Start(code bool, styleAttr string) string {
	if !code {
		return "<pre" + styleAttr + ">"
	}

	return `<pre class="chroma"><code class="language-` +
		stdhtml.EscapeString(p.language) + `">`
}

func (p languagePreWrapper) End(code bool) string {
	if !code {
		return "</pre>"
	}

	return "</code></pre>"
}

var logger = loggers.InitialzeLogger("businessLogger")

func GetMetaData() ([]byte, error) {
	//eventually, a nicer method would be where this one function alone will pull everything and give the whole metadata.
	//that way we can just wrap it with the json and get done with it.
	path := "/Users/raj/liveServers/data/blogs/"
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
	logger.Info("Sent Metadata")

	return data, nil
}

func GetMetaDataSingle(file os.DirEntry) Metadata {
	path := "/Users/raj/liveServers/data/blogs/"
	var blogItem Metadata

	parser := parser.New(parser.WithExtensions(meta.NewParser()))

	content, err := os.ReadFile(filepath.Join(path, file.Name()))
	if err != nil {
		fmt.Println("File Reading Error: ", err)
		return blogItem
	}

	document := parser.Parse(content)

	currentMetadata := document.(*ast.Document).Metadata()

	blogItem = Metadata{
		Title:       currentMetadata["title"].(string),
		Slug:        currentMetadata["slug"].(string),
		Description: currentMetadata["description"].(string),
		Category:    currentMetadata["category"].(string),
		PublishedAt: currentMetadata["publishedAt"].(string),
		ReadingTime: currentMetadata["readingTime"].(int),
	}
	return blogItem
}

func GenerateHTML(slug string) ([]byte, error) {

	if len(slug) == 0 {
		return nil, fmt.Errorf("post not found: %s", slug)
	}
	//just okka post ae kavali dheefniki based on the slug. so taking entire Metadata struct into the fucntion is just meh. but we still need something that can be given as slug easily.
	var result Post
	var targetFile os.DirEntry
	var buf bytes.Buffer
	var jsonBuf bytes.Buffer

	//open the blogs.
	path := "/Users/raj/liveServers/data/blogs/"

	files, err := os.ReadDir(path)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	//find the name of the file that has filename same as the slug.
	for _, file := range files {
		fileName := file.Name()
		if strings.TrimSuffix(fileName, filepath.Ext(fileName)) != slug {
			continue
		}
		targetFile = file
		break
	}
	if targetFile == nil {
		return nil, fmt.Errorf("post not found: %s", slug)
	}
	//take that target file and get the html out of it.
	content, err := os.ReadFile(filepath.Join(path, targetFile.Name()))
	if err != nil {
		fmt.Println("File Reading Error: ", err)
		return nil, err
	}
	parser := parser.New(parser.WithExtensions(meta.NewParser(), extension.NewTableParser()))
	renderer := html.New(
		html.WithExtensions(
			extension.NewTableHTMLRenderer(),
			highlighting.NewHTMLRenderer(
				highlighting.WithFormatterOptions(
					chromahtml.WithClasses(true),
				),
				highlighting.WithCodeBlockFormatterOptions(
					func(
						n *ast.CodeBlock,
						source []byte,
						_ renderer.Context,
					) []chromahtml.Option {

						language, _ := n.Language(source)

						return []chromahtml.Option{
							chromahtml.WithPreWrapper(
								languagePreWrapper{language: language},
							),
						}
					},
				),
			),
		),
	)
	document := parser.Parse(content)
	if err := renderer.Render(&buf, content, document); err != nil {
		fmt.Println("rendering error", err)
		return nil, err
	}
	result.Metadata = GetMetaDataSingle(targetFile)
	result.Content = buf.String()

	encoder := json.NewEncoder(&jsonBuf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", " ")

	if err := encoder.Encode(result); err != nil {
		fmt.Println("encoding error", err)
		return nil, err
	}
	logger.Info("Sent Post", "slug", slug)

	return jsonBuf.Bytes(), nil
}
