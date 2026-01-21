package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
)

type OutputFormat string

const (
	JSONFormat  OutputFormat = "json"
	TableFormat OutputFormat = "table"
	CSVFormat   OutputFormat = "csv"
)

func main() {
	var (
		apiKey  = flag.String("key", "", "Shodan API key (required)")
		query   = flag.String("query", "", "Search query")
		ip      = flag.String("ip", "", "IP address to lookup")
		count   = flag.Bool("count", false, "Count results only")
		limit   = flag.Int("limit", 100, "Maximum number of results")
		format  = flag.String("format", "table", "Output format (json, table, csv)")
		verbose = flag.Bool("v", false, "Verbose output")
	)
	flag.Parse()

	if *apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: Shodan API key is required")
		fmt.Fprintln(os.Stderr, "Usage: shodan-recon -key YOUR_API_KEY [options]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	client := NewShodanClient(*apiKey)
	outputFormat := OutputFormat(strings.ToLower(*format))

	if *verbose {
		fmt.Fprintf(os.Stderr, "Using Shodan API with output format: %s\n", outputFormat)
	}

	switch {
	case *ip != "":
		hostInfo, err := client.HostInfo(*ip)
		if err != nil {
			log.Fatalf("Failed to get host info: %v", err)
		}
		outputHostInfo(hostInfo, outputFormat)

	case *query != "":
		if *count {
			total, err := client.Count(*query)
			if err != nil {
				log.Fatalf("Failed to count results: %v", err)
			}
			fmt.Printf("Total results for '%s': %d\n", *query, total)
		} else {
			results, err := client.Search(*query, *limit)
			if err != nil {
				log.Fatalf("Failed to search: %v", err)
			}
			outputSearchResults(results, outputFormat, *verbose)
		}

	default:
		fmt.Fprintln(os.Stderr, "Error: Either -ip or -query must be specified")
		flag.PrintDefaults()
		os.Exit(1)
	}
}

func outputHostInfo(host *HostInfo, format OutputFormat) {
	switch format {
	case JSONFormat:
		data, _ := json.MarshalIndent(host, "", "  ")
		fmt.Println(string(data))

	case TableFormat:
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "IP:\t", host.IPStr)
		fmt.Fprintln(w, "Organization:\t", host.Organization)
		fmt.Fprintln(w, "OS:\t", host.OS)
		fmt.Fprintln(w, "Country:\t", host.Location.CountryName)
		fmt.Fprintln(w, "City:\t", host.Location.City)
		fmt.Fprintln(w, "Hostnames:\t", strings.Join(host.Hostnames, ", "))
		fmt.Fprintln(w, "Domains:\t", strings.Join(host.Domains, ", "))
		fmt.Fprintln(w, "Ports:\t", fmt.Sprintf("%v", host.Ports))
		if len(host.Vulns) > 0 {
			fmt.Fprintln(w, "Vulnerabilities:\t", strings.Join(host.Vulns, ", "))
		}
		w.Flush()

	case CSVFormat:
		w := csv.NewWriter(os.Stdout)
		w.Write([]string{"IP", "Organization", "OS", "Country", "City", "Hostnames", "Domains", "Ports", "Vulnerabilities"})
		w.Write([]string{
			host.IPStr,
			host.Organization,
			host.OS,
			host.Location.CountryName,
			host.Location.City,
			strings.Join(host.Hostnames, ";"),
			strings.Join(host.Domains, ";"),
			fmt.Sprintf("%v", host.Ports),
			strings.Join(host.Vulns, ";"),
		})
		w.Flush()
	}
}

func outputSearchResults(results *SearchResults, format OutputFormat, verbose bool) {
	if verbose {
		fmt.Fprintf(os.Stderr, "Found %d total results, showing %d\n", results.Total, len(results.Matches))
	}

	switch format {
	case JSONFormat:
		data, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(data))

	case TableFormat:
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "IP\tOrganization\tCountry\tPorts\tHostnames")
		for _, host := range results.Matches {
			fmt.Fprintf(w, "%s\t%s\t%s\t%v\t%s\n",
				host.IPStr,
				host.Organization,
				host.Location.CountryName,
				host.Ports,
				strings.Join(host.Hostnames[:min(len(host.Hostnames), 2)], ", "))
		}
		w.Flush()

	case CSVFormat:
		w := csv.NewWriter(os.Stdout)
		w.Write([]string{"IP", "Organization", "Country", "City", "Ports", "Hostnames", "Domains"})
		for _, host := range results.Matches {
			w.Write([]string{
				host.IPStr,
				host.Organization,
				host.Location.CountryName,
				host.Location.City,
				fmt.Sprintf("%v", host.Ports),
				strings.Join(host.Hostnames, ";"),
				strings.Join(host.Domains, ";"),
			})
		}
		w.Flush()
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
