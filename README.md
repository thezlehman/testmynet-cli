# testmynet-cli

A comprehensive CLI client for testing network performance using the excellent [testmy.net](http://testmy.net) service.

## Features

- **Download Speed Test**: Test your download bandwidth
- **Upload Speed Test**: Test your upload bandwidth  
- **Latency Test**: Measure TCP connection latency
- **All Tests**: Run download, upload, and latency tests together
- **Multiple Server Locations**: Choose from 12 global test servers
- **CSV Output**: Machine-readable results for automation
- **Rate Limiting**: Built-in protection to avoid overloading testmy.net servers

## Installation

### From Source
```bash
git clone https://github.com/yourusername/testmynet-cli.git
cd testmynet-cli
go build
```

### Quick Start
```bash
# Run all tests (default)
./testmynet-cli

# Run specific test types
./testmynet-cli --test download
./testmynet-cli --test upload  
./testmynet-cli --test latency

# Use different test size (in KB)
./testmynet-cli --size 512000  # 500MB test

# Use different server location
./testmynet-cli --location ny   # New York server

# Get CSV output for automation
./testmynet-cli --csv
```

## Usage

```
Usage: testmynet-cli [options]

Options:
  -test string
        Test type: download, upload, latency, or all (default "all")
  -size int
        Test size in KBytes (default 102400)
  -location string
        TestMyNet location (default "co3")
  -server string
        TestMyNet server (Overrides location)
  -csv
        Output results in CSV format
  -dry-run
        Dry-run mode (fake results for testing)
  -verbose
        Verbose mode (use multiple times to increase level)
  -I-WANT-TO-GET-BANNED
        Bypass rate limiting (not recommended)
```

## Server Locations

Use `--location help` to see all available locations:

| Code | Location |
|------|----------|
| au2  | Australia >> Sydney, AU |
| ca   | Bay Area US >> California, CA, USA |
| co3  | Central US >> Colorado Springs, CO, USA |
| de   | Europe >> Frankfurt, DE |
| fl   | East Coast US >> Miami, FL |
| in   | Asia >> Bangalore, IN |
| jp   | Asia >> Tokyo, JP |
| lax  | West Coast US >> Los Angeles, CA, USA |
| ny   | East Coast US >> New York, NY, USA |
| sf   | West Coast US >> San Francisco, CA, USA |
| sg   | Asia >> Singapore, SG |
| tx   | Central US >> Dallas, TX, USA |
| uk   | Europe >> London, GB |

## Examples

### Basic Usage
```bash
# Test all (download, upload, latency) with default 100MB size
./testmynet-cli

# Test download only with 500MB
./testmynet-cli --test download --size 512000

# Test from New York server
./testmynet-cli --location ny
```

### High-Speed Connections
For connections over 300 Mbps, use larger test sizes:
```bash
# 500MB test for accurate results on fast connections
./testmynet-cli --size 512000

# 1GB test for very fast connections
./testmynet-cli --size 1024000
```

### Automation & Scripting
```bash
# CSV output for parsing
./testmynet-cli --csv > results.csv

# Individual test types in scripts
./testmynet-cli --test latency --csv
```

## Output Formats

### Standard Output
```
Download: 105 MB bytes from http://co3.testmy.net in 2.1s. Bandwidth = 318.268 Mbps

Upload: 105 MB bytes to http://co3.testmy.net in 3.2s. Bandwidth = 262.144 Mbps

Latency to http://co3.testmy.net: 45.23 ms
```

### CSV Output
```
download,http://co3.testmy.net,105 MB,2.10,318.268
upload,http://co3.testmy.net,105 MB,3.20,262.144
latency,http://co3.testmy.net,45.23
```

## Rate Limiting

The tool includes built-in rate limiting (1 minute between runs) to be respectful to testmy.net servers. You can bypass this for testing with `--I-WANT-TO-GET-BANNED`, but please use responsibly.

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project maintains the original license from [marcopaganini/testmynet-cli](https://github.com/marcopaganini/testmynet_cli).

## Acknowledgments

- Original project by [Marco Paganini](https://github.com/marcopaganini)
- [TestMy.net](http://testmy.net) for providing the excellent speed testing service
- Enhanced with upload testing, latency measurement, and improved usability

## Changes from Original

This fork adds several enhancements:
- **Upload testing** functionality
- **Latency measurement** using TCP connections  
- **"All tests" mode** to run download, upload, and latency together
- **Improved default settings** (100MB default size, 1-minute rate limit)
- **Better documentation** and examples
- **CSV output formatting** improvements for all test types
