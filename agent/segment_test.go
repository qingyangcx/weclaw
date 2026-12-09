package agent

import (
	"reflect"
	"strings"
	"testing"
)

func collectSegments() (*[]string, SegmentFunc) {
	var got []string
	return &got, func(text string) { got = append(got, text) }
}

func TestReplySegmenterDropsNarrationBeforeToolCall(t *testing.T) {
	for _, withCallback := range []bool{false, true} {
		got, emit := collectSegments()
		seg := &replySegmenter{}
		if withCallback {
			seg.emit = emit
		}

		seg.add("我先查一下。")
		seg.boundary()
		seg.boundary() // back-to-back tool calls
		seg.add("明天晴。")

		if len(*got) != 0 {
			t.Fatalf("callback=%v: emitted narration: %q", withCallback, *got)
		}
		if rest := seg.rest(); rest != "明天晴。" {
			t.Fatalf("callback=%v: rest() = %q, want %q", withCallback, rest, "明天晴。")
		}
	}
}

func TestReplySegmenterFallsBackToNarration(t *testing.T) {
	seg := &replySegmenter{}
	seg.add("first step. ")
	seg.boundary()
	seg.add("done, see the file.")
	seg.boundary()
	seg.add("  \n")

	if rest := seg.rest(); rest != "done, see the file." {
		t.Fatalf("rest() = %q, want the last narration", rest)
	}
}

func TestReplySegmenterEmitsLongParagraphs(t *testing.T) {
	got, emit := collectSegments()
	seg := &replySegmenter{emit: emit}

	first := strings.Repeat("段", minParagraphSegmentRunes)
	seg.add("short intro\n\n")
	if len(*got) != 0 {
		t.Fatalf("emitted a short paragraph: %q", *got)
	}
	seg.add(first)
	seg.add("\n\nsecond paragraph, still being written")

	if want := []string{"short intro\n\n" + first}; !reflect.DeepEqual(*got, want) {
		t.Fatalf("segments = %q, want %q", *got, want)
	}
	if rest := seg.rest(); rest != "second paragraph, still being written" {
		t.Fatalf("rest() = %q", rest)
	}
}

func TestReplySegmenterDoesNotSplitCodeBlocks(t *testing.T) {
	got, emit := collectSegments()
	seg := &replySegmenter{emit: emit}

	code := "```go\n" + strings.Repeat("x := 1\n\n", minParagraphSegmentRunes/4)
	seg.add(code)
	if len(*got) != 0 {
		t.Fatalf("split inside an open code block: %q", *got)
	}

	seg.add("```\n\nafter the block")
	if want := []string{strings.TrimSpace(code + "```")}; !reflect.DeepEqual(*got, want) {
		t.Fatalf("segments = %q, want %q", *got, want)
	}
	if rest := seg.rest(); rest != "after the block" {
		t.Fatalf("rest() = %q", rest)
	}
}
