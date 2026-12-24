// agentchi-hook is the hook relay for agents that run hooks as commands on Windows (Codex). It reads the hook payload
// on stdin and posts it to Agentchi; it never fails, so the agent keeps working when Agentchi is not running.
//
//	agentchi-hook event      [--agent codex] [--addr 127.0.0.1:47821]   fire and forget
//	agentchi-hook permission [--agent codex] [--addr 127.0.0.1:47821]   waits for the dock, prints its answer
package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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
		record("%s %d bytes: cannot reach Agentchi: %v", kind, len(body), err)
		return
	}
	defer resp.Body.Close()
	record("%s %d bytes: Agentchi answered %s", kind, len(body), resp.Status)
	if resp.StatusCode == http.StatusOK { // 204: no answer, the agent asks in its own prompt
		io.Copy(os.Stdout, resp.Body)
	}
}

// record adds a line to %APPDATA%\agentchi\hook.log, which tells "the agent never ran the hook" (no line) apart from
// "the hook ran but did not reach Agentchi". It holds no part of the payload. The file starts over past 64 KB.
func record(format string, args ...any) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "agentchi")
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	path := filepath.Join(dir, "hook.log")
	flag := os.O_APPEND
	if st, err := os.Stat(path); err == nil && st.Size() > 64<<10 {
		flag = os.O_TRUNC
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|flag, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, time.Now().Format("2006-01-02 15:04:05 ")+format+"\n", args...)
}
