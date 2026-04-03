# gemini-image-cli

A minimal Go CLI that generates images using the [Google Gemini Image Generation API](https://ai.google.dev/gemini-api/docs/image-generation) and saves them as PNG files.

## Prerequisites

- Go 1.22+
- A [Google AI Studio API key](https://aistudio.google.com/apikey) (free)

```powershell
# PowerShell – current session
$env:GEMINI_API_KEY = "your-key-here"

# PowerShell – permanent
[System.Environment]::SetEnvironmentVariable("GEMINI_API_KEY", "your-key-here", "User")
```

```bash
# bash/zsh
export GEMINI_API_KEY="your-key-here"
```

## Usage

Run from the `scripts/` directory:

```
go run . [flags] <prompt words...>
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `-o`, `--output FILE` | `image-NNN.png` | Output file path |
| `-m`, `--model MODEL` | `gemini-3.1-flash-image-preview` | Gemini model |
| `--aspect RATIO` | `1:1` | Aspect ratio (`1:1`, `16:9`, `9:16`, `3:2`, `4:3`, …) |

### Models

| Model | Best for |
|---|---|
| `gemini-3.1-flash-image-preview` | All-round quality/speed (default) |
| `gemini-2.5-flash-image` | Fast, high-volume, lower cost |
| `gemini-3-pro-image-preview` | Professional assets, complex prompts, 4K |

## Examples

```bash
# Basic – auto-names output image-001.png
go run . "a red apple on a white background"

# Custom output and aspect ratio
go run . --output hero.png --aspect 16:9 "misty mountain at golden hour"

# Pro model, portrait crop
go run . -m gemini-3-pro-image-preview --aspect 3:2 "studio product shot of a coffee mug"
```

Output: prints the saved file path to stdout. All diagnostics go to stderr.

Exit codes: `0` success · `1` invalid args · `2` API error · `3` write error

## Copilot / Agent Skill

`SKILL.md` packages this tool as a reusable VS Code Copilot agent skill so any agent session can call it directly.
