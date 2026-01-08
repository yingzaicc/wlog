# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial project structure and Go module setup
- Core logger interface and implementation
- Six log levels: Trace, Debug, Info, Warn, Error, Fatal
- Structured logging with WithField/WithFields support
- Multiple formatters:
  - TextFormatter - plain text output
  - JSONFormatter - JSON structured output
  - ConsoleFormatter - colored console output
- Multiple output targets:
  - StdoutOutput - standard output
  - StderrOutput - standard error
  - FileOutput - file output with thread-safe writes
  - MultiOutput - write to multiple outputs
  - WriterOutput - io.Writer adapter
- Configuration options pattern
- Global logger instance
- Comprehensive unit tests
- Example code (basic and advanced)
- Documentation (README, REQUIREMENTS, ROADMAP)

## [1.0.0] - 2025-01-08

### Added
- Initial release of wlog
- Core logging functionality
- Support for multiple log levels and formatters
- Basic file and console output
- Structured logging capabilities
- Complete test suite
- Documentation and examples

### Features
- 6 log levels (Trace, Debug, Info, Warn, Error, Fatal)
- Structured logging with fields
- Multiple output formats (text, JSON, console)
- Thread-safe operations
- Chainable API for adding fields
- Customizable configuration
- Standard logger instance

[Unreleased]: https://github.com/yingzai/wlog/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/yingzai/wlog/releases/tag/v1.0.0
