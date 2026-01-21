# Shodan Recon Tool

A Golang-based bug bounty reconnaissance tool that leverages the Shodan API for host intelligence gathering and vulnerability assessment.

## Features

- **Host Information Lookup**: Detailed information about specific IP addresses
- **Search Queries**: Find hosts based on various criteria
- **Multiple Output Formats**: JSON, table, and CSV output
- **Vulnerability Detection**: Identify known vulnerabilities
- **Geolocation Data**: Country, city, and coordinates
- **Port Scanning Results**: Open ports and services

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd shodan_recon_tool
```

2. Build the tool:
```bash
go build -o shodan-recon
```

## Usage

### Prerequisites
You need a Shodan API key. Get one from [https://account.shodan.io/](https://account.shodan.io/)

### Basic Commands

#### Host Information Lookup
```bash
./shodan-recon -key YOUR_API_KEY -ip 8.8.8.8
```

#### Search for Hosts
```bash
./shodan-recon -key YOUR_API_KEY -query "apache country:US"
```

#### Count Results Only
```bash
./shodan-recon -key YOUR_API_KEY -query "nginx" -count
```

#### Output Formats
```bash
# JSON output
./shodan-recon -key YOUR_API_KEY -query "ssh" -format json

# CSV output
./shodan-recon -key YOUR_API_KEY -query "ftp" -format csv

# Table output (default)
./shodan-recon -key YOUR_API_KEY -query "http" -format table
```

### Command Line Options

- `-key`: Shodan API key (required)
- `-query`: Search query for finding hosts
- `-ip`: IP address to lookup
- `-count`: Count results only (no host details)
- `-limit`: Maximum number of results (default: 100)
- `-format`: Output format - json, table, or csv (default: table)
- `-v`: Verbose output

### Search Query Examples

#### By Technology
```bash
./shodan-recon -key YOUR_API_KEY -query "apache"
./shodan-recon -key YOUR_API_KEY -query "nginx"
./shodan-recon -key YOUR_API_KEY -query "iis"
```

#### By Location
```bash
./shodan-recon -key YOUR_API_KEY -query "country:US"
./shodan-recon -key YOUR_API_KEY -query "city:New York"
```

#### By Port/Service
```bash
./shodan-recon -key YOUR_API_KEY -query "port:22"
./shodan-recon -key YOUR_API_KEY -query "ssh"
./shodan-recon -key YOUR_API_KEY -query "ftp"
```

#### Combined Queries
```bash
./shodan-recon -key YOUR_API_KEY -query "apache country:US port:80"
./shodan-recon -key YOUR_API_KEY -query "nginx city:London port:443"
```

#### Vulnerability Hunting
```bash
./shodan-recon -key YOUR_API_KEY -query "vuln:CVE-2021-44228"
./shodan-recon -key YOUR_API_KEY -query "has_vuln:true"
```

### Bug Bounty Recon Examples

#### Find Exposed Services
```bash
# Find exposed databases
./shodan-recon -key YOUR_API_KEY -query "mongodb"
./shodan-recon -key YOUR_API_KEY -query "redis"

# Find exposed admin panels
./shodan-recon -key YOUR_API_KEY -query "admin login"
./shodan-recon -key YOUR_API_KEY -query "wp-admin"
```

#### Target Specific Organizations
```bash
./shodan-recon -key YOUR_API_KEY -query "org:Target Corporation"
./shodan-recon -key YOUR_API_KEY -query "hostname:target.com"
```

#### Find Misconfigurations
```bash
# Default credentials
./shodan-recon -key YOUR_API_KEY -query "default password"

# Open directories
./shodan-recon -key YOUR_API_KEY -query "http.title:\"Index of\""
```

## Output Examples

### Table Format
```
IP              Organization    Country    Ports    Hostnames
8.8.8.8         Google LLC      US        [53]     dns.google
1.1.1.1         Cloudflare      US        [53 443] one.one.one.one
```

### JSON Format
```json
{
  "matches": [
    {
      "ip_str": "8.8.8.8",
      "hostnames": ["dns.google"],
      "location": {
        "country_code": "US",
        "country_name": "United States",
        "city": "Mountain View"
      },
      "ports": [53],
      "organization": "Google LLC"
    }
  ],
  "total": 1
}
```

## Security Considerations

- Store your API key securely (consider using environment variables)
- Respect rate limits and terms of service
- Use results responsibly and ethically
- Don't use for unauthorized scanning

## Rate Limits

- Free tier: 1 request per second
- API membership: Higher limits available
- Check your Shodan account for current limits

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This tool is for educational and authorized security testing purposes only. Users are responsible for compliance with applicable laws and terms of service.