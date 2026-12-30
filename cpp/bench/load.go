// load PORT SECONDS CONNS PATH...: keep-alive GET requests with gzip. Prints requests per second, latency, server CPU and memory. Linux only.
package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func cpu(pid string) float64 {
	b, _ := os.ReadFile("/proc/" + pid + "/stat")
	f := strings.Fields(string(b[strings.LastIndex(string(b), ")")+2:]))
	u, _ := strconv.Atoi(f[11])
	s, _ := strconv.Atoi(f[12])
	return float64(u+s) / 100
}
func rss(pid string) string {
	b, _ := os.ReadFile("/proc/" + pid + "/status")
	out := ""
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmRSS") || strings.HasPrefix(l, "VmHWM") {
			out += strings.Join(strings.Fields(l), " ") + " "
		}
	}
	return out
}
func main() {
	port := os.Args[1]
	sec, _ := strconv.ParseFloat(os.Args[2], 64)
	n, _ := strconv.Atoi(os.Args[3])
	o, _ := exec.Command("sh", "-c", "ss -ltnp | grep ':"+port+" ' | grep -o 'pid=[0-9]*' | head -1 | cut -d= -f2").Output()
	pid := strings.TrimSpace(string(o))
	fmt.Println(port, "idle", rss(pid))
	for _, path := range os.Args[4:] {
		var mu sync.Mutex
		var all []float64
		bad := 0
		var wg sync.WaitGroup
		c0 := cpu(pid)
		end := time.Now().Add(time.Duration(sec * float64(time.Second)))
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c, err := net.Dial("tcp", "127.0.0.1:"+port)
				if err != nil {
					return
				}
				defer c.Close()
				r := bufio.NewReaderSize(c, 65536)
				req := []byte("GET " + path + " HTTP/1.1\r\nHost: 127.0.0.1:" + port + "\r\nAccept-Encoding: gzip\r\n\r\n")
				var l []float64
				b := 0
				for time.Now().Before(end) {
					t := time.Now()
					c.Write(req)
					resp, err := http.ReadResponse(r, nil)
					if err != nil {
						b++
						break
					}
					io.Copy(io.Discard, resp.Body)
					if resp.StatusCode != 200 {
						b++
					}
					l = append(l, float64(time.Since(t).Microseconds())/1000)
				}
				mu.Lock()
				all = append(all, l...)
				bad += b
				mu.Unlock()
			}()
		}
		wg.Wait()
		sort.Float64s(all)
		k := len(all)
		if k == 0 {
			fmt.Println(path, "none")
			continue
		}
		fmt.Printf("%s %-22s %7.0f req/s p50 %.2f p99 %.2f ms cpu %.0f us/req bad %d\n", port, path, float64(k)/sec, all[k/2], all[k*99/100], (cpu(pid)-c0)*1e6/float64(k), bad)
	}
	fmt.Println(port, "after", rss(pid))
}
