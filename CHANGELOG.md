# Changelog

## [Enhanced] - 2024-12-XX

### Added
- **Upload Testing**: Added `--test upload` functionality to test upload bandwidth
- **Latency Testing**: Added `--test latency` to measure TCP connection latency  
- **All Tests Mode**: Added `--test all` to run download, upload, and latency tests together
- **Enhanced CSV Output**: CSV format now includes test type as first column for all test types
- **Improved Documentation**: Comprehensive README with examples and usage guide

### Changed
- **Default Test Type**: Changed from `download` to `all` - now runs all tests by default
- **Default Test Size**: Increased from 10MB to 100MB (102,400 KB) for better accuracy on modern connections
- **Rate Limiting**: Reduced from 15 minutes to 1 minute between tests for better usability
- **Output Format**: Improved readability and consistency across all test types
- **Dry-run Mode**: Now correctly reflects the specified test size instead of hardcoded 1MB

### Technical Improvements
- Added support for multiple test types in a single run
- Better error handling and user feedback
- Modular code structure with separate functions for each test type
- Enhanced command-line argument validation

### Dependencies
- Added `bytes` package for upload functionality
- Added `net` package for latency testing
- Maintained compatibility with existing dependencies

## [Original] - Previous

Original implementation by Marco Paganini supporting download testing only.
