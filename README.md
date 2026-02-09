# Coherer - Semantic File Explorer

A Go application that analyzes files and directories to determine their semantic meaning based on filenames, paths, and content patterns.

## Overview

Coherer behaves like a Linux **file** tool but focuses on **semantic meaning** rather than just file types. It recognizes common development files (like `.gitignore`, `Dockerfile`, `package.json`) and explains their purpose in a project.

## Features

- **Path-based recognition**: Identifies files by exact name, directory patterns, and path patterns
- **Content analysis**: Falls back to MIME matching for unknown files
- **Extensible**: Easy to add new file patterns via NDJSON knowledge database


## Installation

### Build from source

```bash
# Clone or navigate to the project directory
cd /home/kevit/Projects/coherer

# Build the application
go build -o coherer ./cmd/coherer

# Optionally install to your PATH
sudo cp coherer /usr/local/bin/
sudo cp knowledge.json /usr/local/bin/
```

## Usage

```bash
# Analyze a file
./coherer /path/to/project/.gitignore
# Output: Git ignore rules - specifies files/patterns to exclude from version control

# Analyze a directory
./coherer /path/to/project/.git
# Output: Git repository metadata - this directory is under Git version control

# Analyze a configuration file
./coherer /path/to/project/Dockerfile
# Output: Docker image definition - instructions to build a containerized application

# Unknown file (no match)
./coherer /path/to/random.xyz
# Output: No semantic match found. Would you like to ask the local LLM?
# Exit code: 1
```

### Exit Codes

- **0**: Semantic match found (description printed to stdout)
- **1**: No match found (suggestion printed to stderr)

## Knowledge Database

The `knowledge.json` file contains semantic mappings in NDJSON format. Each line is a JSON object with:

```json
{
  "pathPatterns": [".gitignore", "*/.gitignore"],
  "exactName": ".gitignore",
  "directoryPattern": false,
  "contentPatterns": [],
  "description": "Git ignore rules - specifies files/patterns to exclude from version control",
  "referenceUrl": "https://git-scm.com/docs/gitignore"
}
```

### Fields

- **pathPatterns**: List of path patterns (supports `*` wildcard)
- **exactName**: The exact filename or directory name to match
- **directoryPattern**: `true` if this is a directory, `false` for files
- **contentPatterns**: Text patterns to search for in file content (fallback)
- **description**: Semantic description of the file's purpose
- **referenceUrl** (optional): External documentation URL for more information

### Currently Recognized Files

The knowledge database includes 30+ common development files:

**Version Control & Configuration:**
- `.gitignore`, `.git/`, `.github/workflows/`
- `.editorconfig`, `.env`

**Build & Dependencies:**
- `Dockerfile`, `docker-compose.yml`, `Makefile`
- `package.json`, `go.mod`, `requirements.txt`, `Cargo.toml`
- `Gemfile`, `Pipfile`, `yarn.lock`, `package-lock.json`

**Documentation:**
- `README.md`, `LICENSE`, `CONTRIBUTING.md`

**CI/CD:**
- `.gitlab-ci.yml`, `Jenkinsfile`, `.travis.yml`
- `terraform.tf`, `Vagrantfile`

**Code Quality:**
- `.eslintrc`, `.prettierrc`, `.babelrc`
- `tsconfig.json`, `.nvmrc`

## Extending the Knowledge Database

Add new entries to `knowledge.json`:

```bash
# Add a new entry (append to the file)
echo '{"pathPatterns":["myfile.conf"],"exactName":"myfile.conf","directoryPattern":false,"contentPatterns":[],"description":"My custom configuration file","referenceUrl":"https://example.com/docs"}' >> knowledge.json
```

## Ollama Integration (Learning Mode)

Coherer integrates with **Ollama** to automatically learn about unknown files and add them to the knowledge database.

   ```
   OLLAMA_MODEL="gemma3:1b" ./coherer .giti
   ```

### Usage

When Coherer encounters an unknown file, it automatically:
1. Calls Ollama with the filename and content sample (for text files)
2. Receives a semantic description
3. Adds the entry to `knowledge.json` for future use

### Environment Variables

- **`OLLAMA_MODEL`**: Specify which Ollama model to use (default: `llama3.2`)
- **`OLLAMA_URL`**: Custom Ollama API endpoint (default: `http://localhost:11434/api/generate`)

### Limitations

- Binary files are analyzed by filename only (no content sent to LLM)
- Content samples are limited to 500 characters for performance
- Requires Ollama server running locally or remotely
- 60-second timeout per LLM inference

## Detection Pipeline

Coherer uses a priority-based detection system:

1. **Exact filename match** - Fastest, matches specific filenames like `.gitignore`
2. **Directory pattern match** - Matches directory names like `.git/`
3. **Path pattern match** - Matches wildcards like `*/.github/workflows/*`
4. **Content pattern match** - Searches file content for known patterns (e.g., `FROM ` in Dockerfiles)

## Testing

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Test specific package
go test ./internal/knowledge
```


### Planned Features

- **Caching**: Cache analysis results for frequently accessed files

### Security

- **Path validation**: Prevent directory traversal attacks
- **Content size limits**: Avoid memory exhaustion on large files
- **Sandboxing**: Isolate LLM calls for security

```

## Contributing

To add support for new file types:

1. Add entries to `knowledge.json` with appropriate patterns
2. Test with `go test ./...`
3. Submit a pull request with your additions

## License

MIT License - see LICENSE file for details
