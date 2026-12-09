package agent

import (
	"context"
	"strings"
	"unicode/utf8"
)

// minParagraphSegmentRunes is how much finished text must build up before it is
// sent ahead of the rest. Smaller values turn one answer into many chat bubbles.
const minParagraphSegmentRunes = 400

// SegmentFunc receives a finished part of a reply while the agent is still
// working. It must not block for long: it runs on the agent's read path.
type SegmentFunc func(text string)

// StreamingChatAgent is implemented by agents that can hand over finished parts
// of a reply before the whole turn completes. The returned string is the text
// that was not passed to onSegment; it is empty when everything was.
type StreamingChatAgent interface {
	ChatStream(ctx context.Context, conversationID string, message string, attachments []Attachment, onSegment SegmentFunc) (string, error)
}

// replySegmenter collects streamed reply text and emits finished parts early:
// everything written before a tool call, and whole paragraphs of a long answer.
type replySegmenter struct {
	buf     strings.Builder
	emit    SegmentFunc
	emitted bool
}

// add appends streamed text and emits completed paragraphs once enough built up.
func (s *replySegmenter) add(text string) {
	s.buf.WriteString(text)
	if s.emit == nil {
		return
	}
	buffered := s.buf.String()
	cut := paragraphCut(buffered)
	if cut <= 0 || utf8.RuneCountInString(buffered[:cut]) < minParagraphSegmentRunes {
		return
	}
	s.buf.Reset()
	s.buf.WriteString(buffered[cut:])
	s.send(buffered[:cut])
}

// boundary marks a point where the agent stops talking to do something else
// (a tool call); whatever it said so far is complete and gets emitted.
func (s *replySegmenter) boundary() {
	if s.emit == nil {
		return
	}
	buffered := s.buf.String()
	s.buf.Reset()
	s.send(buffered)
}

// rest returns the text that was not emitted.
func (s *replySegmenter) rest() string {
	return strings.TrimSpace(s.buf.String())
}

func (s *replySegmenter) send(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	s.emitted = true
	s.emit(text)
}

// paragraphCut returns the index just past the last blank line in text that is
// not inside a fenced code block, or 0 if there is none.
func paragraphCut(text string) int {
	cut := 0
	inFence := false
	pos := 0
	for pos < len(text) {
		end := strings.IndexByte(text[pos:], '\n')
		if end < 0 {
			break
		}
		line := text[pos : pos+end]
		next := pos + end + 1
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
		} else if !inFence && strings.TrimSpace(line) == "" && pos > 0 {
			cut = next
		}
		pos = next
	}
	return cut
}
