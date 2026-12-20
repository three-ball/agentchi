// agentchi-hook is the hook relay for agents that run hooks as commands on Windows (Codex). It reads the hook payload
// on stdin and posts it to Agentchi; it never fails, so the agent keeps working when Agentchi is not running.
//
//	agentchi-hook event      [--agent codex] [--addr 127.0.0.1:47821]   fire and forget
//	agentchi-hook permission [--agent codex] [--addr 127.0.0.1:47821]   waits for the dock, prints its answer
package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 || (os.Args[1] != "event" && os.Args[1] != "permission") {
		os.Stderr.WriteString("usage: agentchi-hook event|permission [--agent codex] [--addr host:port]\n")
		return
	}
	kind, agent, addr := os.Args[1], "", os.Getenv("AGENTCHI_ADDR")
	if addr == "" {
		addr = "127.0.0.1:47821"
	}
	for i := 2; i+1 < len(os.Args); i += 2 {
		switch os.Args[i] {
		case "--agent":
			agent = os.Args[i+1]
		case "--addr":
			addr = os.Args[i+1]
		}
	}
	body, _ := io.ReadAll(os.Stdin)
	url := "http://" + addr + "/" + kind
	if agent != "" {
		url += "?agent=" + agent
	}
	timeout := 2 * time.Second
	if kind == "permission" {
		timeout = 125 * time.Second // the dock gives up after 110 s
	}
	resp, err := (&http.Client{Timeout: timeout}).Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK { // 204: no answer, the agent asks in its own prompt
		io.Copy(os.Stdout, resp.Body)
	}
}
