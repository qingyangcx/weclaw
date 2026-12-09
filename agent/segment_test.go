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

func TestReplySegmenterWithoutCallbackKeepsEverything(t *testing.T) {
	seg := &replySegmenter{}
	seg.add("checking first. ")
	seg.boundary()
	seg.add(strings.Repeat("长", minParagraphSegmentRunes) + "\n\nthe answer")

	want := "checking first. " + strings.Repeat("长", minParagraphSegmentRunes) + "\n\nthe answer"
	if got := seg.rest(); got != want {
		t.Fatalf("rest() = %q, want %q", got, want)
	}
	if seg.emitted {
		t.Fatal("emitted = true without a callback")
	}
}

func TestReplySegmenterEmitsTextBeforeToolCall(t *testing.T) {
	got, emit := collectSegments()
	seg := &replySegmenter{emit: emit}

	seg.add("我先看一下。")
	seg.boundary()
	seg.boundary() // back-to-back tool calls add nothing
	seg.add("  \n")
	seg.boundary() // whitespace alone is not a segment
	seg.add("明天晴。")

	if want := []string{"我先看一下。"}; !reflect.DeepEqual(*got, want) {
		t.Fatalf("segments = %q, want %q", *got, want)
	}
	if rest := seg.rest(); rest != "明天晴。" {
		t.Fatalf("rest() = %q, want %q", rest, "明天晴。")
	}
}

func TestReplySegmenterEmitsEverythingLeavesEmptyRest(t *testing.T) {
	got, emit := collectSegments()
	seg := &replySegmenter{emit: emit}

	seg.add("done, see the file.")
	seg.boundary()

	if len(*got) != 1 || seg.rest() != "" || !seg.emitted {
		t.Fatalf("segments = %q, rest = %q, emitted = %v", *got, seg.rest(), seg.emitted)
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
