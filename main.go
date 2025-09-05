// testmynet_cli - CLI based network bandwidth tester using testmy.net.
//
// See instructions in the README.md file that accompanies this program.
//
// (C) by Marco Paganini <paganini AT paganini DOT net>
//
package main

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"net"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/marcopaganini/logger"
)

const (
	stateFile          = ".testmynet-cli.state"
	minDurationMinutes = 1
)

var (
	// Generic logging object
	log *logger.Logger
)

// WriteCounter counts the number of bytes written to it. It implements to the io.Writer
// interface and we can pass this into io.TeeReader() which will report progress on each
// write cycle.
type WriteCounter struct {
	Total uint64
}

func (wc *WriteCounter) Write(p []byte) (int, error) {
	n := len(p)
	wc.Total += uint64(n)
	wc.PrintProgress()
	return n, nil
}

func (wc WriteCounter) PrintProgress() {
	// Clear the line by using a character return to go back to the start and remove
	// the remaining characters by filling it with spaces
	fmt.Printf("\r%s", strings.Repeat(" ", 35))

	// Return again and print current status of download
	// We use the humanize package to print the bytes in a meaningful way (e.g. 10 MB)
	fmt.Printf("\rDownloading... %s complete", humanize.Bytes(wc.Total))
}

// download retrieves test data from test servers and returns the number of
// bytes effectively read and the time it took to read those bytes.
func download(server string, datasize int, dryrun bool) (int64, time.Duration, error) {
	uri := fmt.Sprintf("%s/dl-%d", server, datasize)
	log.Verbosef(1, "Starting download from %q\n", uri)

	res, err := http.Get(uri)
	if err != nil {
		return 0, 0, err
	}
	defer res.Body.Close()

	// Default values, used if we're doing a dry-run.
	written := int64(datasize * 1024)
	duration := time.Duration(8 * time.Second)

	if !dryrun {
		// Timed download
		tstart := time.Now()

		//written, err = io.Copy(ioutil.Discard, res.Body)
		// modified to use progress counter
		counter := &WriteCounter{}
		written, err = io.Copy(ioutil.Discard, io.TeeReader(res.Body, counter))

		if err != nil {
			return 0, 0, err
		}
		duration = time.Since(tstart)
	}

	log.Verbosef(1, "%d bytes downloaded in %s\n", written, duration)
	return written, duration, nil
}

// upload sends test data to upload servers and returns the number of
// bytes effectively sent and the time it took to send those bytes.
func upload(server string, datasize int, dryrun bool) (int64, time.Duration, error) {
	uri := fmt.Sprintf("%s/ul-%d", server, datasize)
	log.Verbosef(1, "Starting upload to %q\n", uri)

	// Create test data (zeros)
	data := make([]byte, datasize*1024)
	
	// Default values, used if we're doing a dry-run.
	sent := int64(datasize * 1024)
	duration := time.Duration(8 * time.Second)

	if !dryrun {
		// Timed upload
		tstart := time.Now()

		resp, err := http.Post(uri, "application/octet-stream", bytes.NewReader(data))
		if err != nil {
			return 0, 0, err
		}
		defer resp.Body.Close()

		// Read and discard response body
		_, err = io.Copy(ioutil.Discard, resp.Body)
		if err != nil {
			return 0, 0, err
		}
		
		duration = time.Since(tstart)
		sent = int64(len(data))
	}

	log.Verbosef(1, "%d bytes uploaded in %s\n", sent, duration)
	return sent, duration, nil
}

// testLatency measures TCP connection latency to the server
func testLatency(server string, dryrun bool) (time.Duration, error) {
	// Extract hostname from URL
	host := strings.TrimPrefix(server, "http://")
	host = strings.TrimPrefix(host, "https://")
	if idx := strings.Index(host, "/"); idx != -1 {
		host = host[:idx]
	}
	
	target := net.JoinHostPort(host, "80")
	log.Verbosef(1, "Testing latency to %q\n", target)

	if dryrun {
		return 50 * time.Millisecond, nil
	}

	// Perform multiple latency measurements
	const numTests = 5
	var totalLatency time.Duration
	
	for i := 0; i < numTests; i++ {
		start := time.Now()
		conn, err := net.DialTimeout("tcp", target, 10*time.Second)
		if err != nil {
			return 0, fmt.Errorf("failed to connect: %v", err)
		}
		latency := time.Since(start)
		totalLatency += latency
		conn.Close()
		
		if i < numTests-1 {
			time.Sleep(100 * time.Millisecond)
		}
	}
	
	avgLatency := totalLatency / numTests
	log.Verbosef(1, "Average latency: %s\n", avgLatency)
	return avgLatency, nil
}

// homeDir returns the user's home directory or an error if the variable HOME
// is not set, or os.user fails, or the directory cannot be found.
func homeDir() (string, error) {
	// Get home directory from the HOME environment variable first.
	home := os.Getenv("HOME")
	if home == "" {
		usr, err := user.Current()
		if err != nil {
			return "", fmt.Errorf("unable to get information for current user: %q", err)
		}
		home = usr.HomeDir
	}
	_, err := os.Stat(home)
	if os.IsNotExist(err) || !os.ModeType.IsDir() {
		return "", fmt.Errorf("home directory %q must exist and be a directory", home)
	}
	// Other errors than file not found.
	if err != nil {
		return "", err
	}
	return home, nil
}

// overloadProtection returns an error if it's been called less than
// "minDuration" ago. If not, it creates a file under the user directory
// and writes the current timestamp there for future use.
func overloadProtection(stateFile string, minDuration time.Duration) error {
	home, err := homeDir()
	if err != nil {
		return err
	}
	fname := filepath.Join(home, stateFile)
	log.Verbosef(1, "Reading state file: %q\n", fname)

	// If the file exists, we read it and make sure the current time
	// is more than minDuration ahead of the time saved in the file.
	buf, err := ioutil.ReadFile(fname)
	switch {
	// No errors
	case err == nil:
		tim, err := time.Parse(time.UnixDate, string(buf))
		if err != nil {
			return err
		}
		since := time.Since(tim)
		log.Verbosef(1, "Last timestamp: %s, minimum interval: %s, elapsed: %s\n", tim, minDuration, since)
		if since < minDuration {
			return fmt.Errorf("program ran less than %s ago (%s)", minDuration, since)
		}
	// Any errors other than non-existing file
	case !os.IsNotExist(err):
		return err
	}

	// Rewrite current time
	tim := time.Now()
	tformat := tim.Format(time.UnixDate)
	log.Verbosef(1, "Re-writing current time (%s) to state file\n", tformat)

	if err = ioutil.WriteFile(fname, []byte(tformat), 0644); err != nil {
		return err
	}
	return nil
}

func main() {
	log = logger.New("")
	opt := &cmdLineOpts{}

	// Parse command line flags and read config file.
	if err := opt.parseFlags(); err != nil {
		log.Fatalf("Error: %s\n", err)
	}

	// Don't overload testmy.net (unless force is set).
	if !opt.force {
		if err := overloadProtection(stateFile, time.Duration(minDurationMinutes*time.Minute)); err != nil {
			log.Fatalf("Error: %s\n", err)
		}
	}

	// Set verbose level
	verbose := int(opt.verbose)
	if verbose > 0 {
		log.SetVerboseLevel(verbose)
	}

	switch opt.testType {
	case "download":
		runDownloadTest(opt)
	case "upload":
		runUploadTest(opt)
	case "latency":
		runLatencyTest(opt)
	case "all":
		runDownloadTest(opt)
		fmt.Println()
		runUploadTest(opt)
		fmt.Println()
		runLatencyTest(opt)
	}
}

func runDownloadTest(opt *cmdLineOpts) {
	bytes, duration, err := download(opt.server, opt.datasize, opt.dryrun)
	if err != nil {
		log.Fatalf("Error downloading data from %s: %v\n", opt.server, err)
	}

	// Calculate bandwidth and print.
	bw := (float64(bytes) * 8 / duration.Seconds()) / 1e6
	if opt.csv {
		fmt.Printf("download,%s,%s,%.2f,%.3f\n", opt.server, humanize.Bytes(uint64(bytes)), duration.Seconds(), bw)
	} else {
		fmt.Printf("Download: %s bytes from %s in %s. Bandwidth = %.3f Mbps\n",
			humanize.Bytes(uint64(bytes)), opt.server, duration, bw)
	}
}

func runUploadTest(opt *cmdLineOpts) {
	bytes, duration, err := upload(opt.server, opt.datasize, opt.dryrun)
	if err != nil {
		log.Fatalf("Error uploading data to %s: %v\n", opt.server, err)
	}

	// Calculate bandwidth and print.
	bw := (float64(bytes) * 8 / duration.Seconds()) / 1e6
	if opt.csv {
		fmt.Printf("upload,%s,%s,%.2f,%.3f\n", opt.server, humanize.Bytes(uint64(bytes)), duration.Seconds(), bw)
	} else {
		fmt.Printf("Upload: %s bytes to %s in %s. Bandwidth = %.3f Mbps\n",
			humanize.Bytes(uint64(bytes)), opt.server, duration, bw)
	}
}

func runLatencyTest(opt *cmdLineOpts) {
	latency, err := testLatency(opt.server, opt.dryrun)
	if err != nil {
		log.Fatalf("Error testing latency to %s: %v\n", opt.server, err)
	}

	if opt.csv {
		fmt.Printf("latency,%s,%.2f\n", opt.server, float64(latency.Nanoseconds())/1e6)
	} else {
		fmt.Printf("Latency to %s: %.2f ms\n", opt.server, float64(latency.Nanoseconds())/1e6)
	}
}
