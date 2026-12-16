# code-metrics

Summarize source trees by file type, lines and simple comment counts.

## Features

- Extension-based language counts
- total lines
- blank/code/comment estimates
- ignored directories.

Comment counts are heuristic and depend on file extensions; they are not a language parser.

## Requirements

Go 1.21+.

## Installation

```sh
go build -o code-metrics .
```

## Usage

```sh
./code-metrics --help
./code-metrics --root .
```

## License

MIT. See [LICENSE](LICENSE).

## Author

Astafofo Labs: [GitHub](https://github.com/astafofo-labs)
