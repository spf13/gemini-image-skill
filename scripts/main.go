// gemini-image: generate images via the Google Gemini Image Generation API.
//
// Usage:
//
//	go run scripts/ [flags] <prompt words...>
//
// Flags:
//
//	-o, --output FILE     Output path (default: auto-named image-NNN.png in CWD)
//	-m, --model  MODEL    Gemini model (default: gemini-3.1-flash-image-preview)
//	    --aspect RATIO    Aspect ratio: 1:1, 16:9, 9:16, 3:2, etc. (default: 1:1)
//
// Environment:
//
//	GEMINI_API_KEY   Required. Google AI Studio API key.
//
// Output:
//
//	Prints the saved file path to stdout on success.
//	All diagnostics go to stderr.
//
// Exit codes:
//
//	0  success
//	1  invalid arguments
//	2  API error
//	3  file write error
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"google.golang.org/genai"
)

const defaultModel = "gemini-3.1-flash-image-preview"

func main() {
	var outputFile string
	var model string
	var aspectRatio string

	flag.StringVar(&outputFile, "output", "", "Output file path (default: auto-named image-NNN.png)")
	flag.StringVar(&outputFile, "o", "", "Output file path (shorthand)")
	flag.StringVar(&model, "model", defaultModel, "Gemini model to use")
	flag.StringVar(&model, "m", defaultModel, "Gemini model (shorthand)")
	flag.StringVar(&aspectRatio, "aspect", "1:1", "Aspect ratio (e.g. 1:1, 16:9, 9:16, 3:2)")
	flag.Usage = usage
	flag.Parse()

	prompt := strings.Join(flag.Args(), " ")
	apiKey := os.Getenv("GEMINI_API_KEY")

	if err := validateArgs(prompt, apiKey); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		fmt.Fprintln(os.Stderr)
		usage()
		os.Exit(1)
	}

	if outputFile == "" {
		outputFile = outputPath()
	}

	written, err := generateImage(context.Background(), apiKey, model, aspectRatio, prompt, outputFile)
	if err != nil {
		var apiErr *apiError
		if errors.As(err, &apiErr) {
			fmt.Fprintln(os.Stderr, "API error:", err)
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "Write error:", err)
		os.Exit(3)
	}

	fmt.Println(written)
}

func validateArgs(prompt, apiKey string) error {
	if strings.TrimSpace(prompt) == "" {
		return errors.New("prompt is required - provide one or more words after the flags")
	}
	if strings.TrimSpace(apiKey) == "" {
		return errors.New("GEMINI_API_KEY environment variable is not set")
	}
	return nil
}

// outputPath returns the next available image-NNN.png filename in the CWD.
func outputPath() string {
	for i := 1; i <= 999; i++ {
		name := fmt.Sprintf("image-%03d.png", i)
		if _, err := os.Stat(name); os.IsNotExist(err) {
			return name
		}
	}
	return "image-999.png"
}

type apiError struct{ msg string }

func (e *apiError) Error() string { return e.msg }

func generateImage(ctx context.Context, apiKey, model, aspectRatio, prompt, outputFile string) (string, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return "", &apiError{fmt.Sprintf("creating client: %v", err)}
	}

	config := &genai.GenerateContentConfig{
		ResponseModalities: []string{"IMAGE"},
		ImageConfig: &genai.ImageConfig{
			AspectRatio: aspectRatio,
		},
	}

	fmt.Fprintf(os.Stderr, "Generating image (model=%s aspect=%s)...\n", model, aspectRatio)

	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(prompt), config)
	if err != nil {
		return "", &apiError{fmt.Sprintf("generating content: %v", err)}
	}

	for _, part := range resp.Candidates[0].Content.Parts {
		if part.InlineData != nil && strings.HasPrefix(part.InlineData.MIMEType, "image/") {
			// Use the correct extension for the actual MIME type returned by the API.
			outputFile = replaceExt(outputFile, extForMIME(part.InlineData.MIMEType))
			if err := os.WriteFile(outputFile, part.InlineData.Data, 0644); err != nil {
				return "", fmt.Errorf("writing %s: %w", outputFile, err)
			}
			fmt.Fprintf(os.Stderr, "Saved %d bytes to %s\n", len(part.InlineData.Data), outputFile)
			return outputFile, nil
		}
	}

	return "", &apiError{"no image found in response"}
}

// extForMIME returns the file extension (with leading dot) for a given image MIME type.
func extForMIME(mimeType string) string {
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ".png"
	}
}

// replaceExt replaces the extension of path with ext (which must include the dot).
func replaceExt(path, ext string) string {
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		return path[:i] + ext
	}
	return path + ext
}

func usage() {
	fmt.Fprint(os.Stderr, `Usage: go run . [flags] <prompt words...>

Generate an image using the Google Gemini Image Generation API.
Run this from the scripts/ directory (where go.mod lives).

Flags:
  -o, --output FILE   Output file path (default: auto-named image-NNN.png)
  -m, --model  MODEL  Gemini model (default: gemini-3.1-flash-image-preview)
      --aspect RATIO  Aspect ratio: 1:1, 16:9, 9:16, 3:2, 2:3, 4:3, 3:4,
                      4:5, 5:4, 21:9 (default: 1:1)

Environment:
  GEMINI_API_KEY      Required. Google AI Studio API key.

Models:
  gemini-3.1-flash-image-preview  Best all-round quality/speed (default)
  gemini-2.5-flash-image          Fast, high-volume, lower cost
  gemini-3-pro-image-preview      Professional assets, complex prompts, 4K

Examples:
  go run . "a red apple on a white background"
  go run . --output hero.png --aspect 16:9 "misty mountain at golden hour"
  go run . -m gemini-3-pro-image-preview --aspect 3:2 "studio product shot of a coffee mug"

Output: prints the saved file path to stdout. All diagnostics go to stderr.

Exit codes: 0 success, 1 invalid args, 2 API error, 3 write error
`)
}
