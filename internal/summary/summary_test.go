package summary

import "testing"

func TestFirst(t *testing.T) {
	cases := []struct {
		name, in string
		max      int
		want     string
	}{
		{"empty", "", 80, ""},
		{"blank", "  \n\n ", 80, ""},
		{"only code", "```go\nfmt.Println()\n```", 80, ""},
		{"plain sentence", "Fixed the bug. Tests pass now.", 80, "Fixed the bug."},
		{"heading then text", "## Summary\n\nI refactored the parser.", 80, "I refactored the parser."},
		{"heading only", "## Summary", 80, "Summary"},
		{"bullets and bold", "- **Done**: added `Foo` to [docs](http://x.y).\n- more", 80, "Done: added Foo to docs."},
		{"fence skipped", "```\ncode\n```\nAll green.", 80, "All green."},
		{"table skipped", "| a | b |\n|---|---|\nDone here.", 80, "Done here."},
		{"image alt", "![diagram](a.png) shows the flow", 80, "diagram shows the flow"},
		{"vietnamese", "Đã sửa lỗi đăng nhập và thêm bài kiểm tra. Chạy lại để xác nhận.", 80, "Đã sửa lỗi đăng nhập và thêm bài kiểm tra."},
		{"vietnamese truncate", "Đã sửa lỗi đăng nhập và thêm bài kiểm tra cho module thanh toán", 20, "Đã sửa lỗi đăng nhậ…"},
		{"cjk", "已经修复了登录问题。然后添加了测试。", 80, "已经修复了登录问题。"},
		{"numbered", "1. First install the package then run it", 80, "First install the package then run it"},
		{"no sentence end", "version 1.2 is released", 80, "version 1.2 is released"},
		{"truncate", "abcdefghijklmnopqrstuvwxyz", 10, "abcdefghi…"},
	}
	for _, c := range cases {
		if got := First(c.in, c.max); got != c.want {
			t.Errorf("%s: First(%q, %d) = %q, want %q", c.name, c.in, c.max, got, c.want)
		}
	}
}
