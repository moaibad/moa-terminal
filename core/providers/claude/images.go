package claude

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strconv"

	"moa/core/providers"
	"moa/proto"
)

// Images stay in the transcript file: a block only names one, and the UI
// asks for it when shown. Inlining base64 would make every snapshot (and
// every change hash) as big as all the screenshots of the conversation.

// maxImageData bounds one image sent to the UI (base64 characters).
const maxImageData = 12 << 20

// imageLoc is where an image's record sits in the transcript file, and
// which of the record's images it is.
type imageLoc struct {
	offset int64
	length int
	index  int
}

type foundImage struct {
	toolUseID string // "" for an image the user sent
	mime      string
	data      string
}

var allowedImage = map[string]bool{"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true}

// imagesIn lists a content array's images in a fixed order (the user's own
// and those inside tool results), the same order on every read so an
// index names one image.
func imagesIn(content json.RawMessage) []foundImage {
	blocks, ok := decodeBlocks(content)
	if !ok {
		return nil
	}
	var out []foundImage
	take := func(b rawBlock, tool string) {
		if b.Type == "image" && b.Source.Type == "base64" && b.Source.Data != "" && allowedImage[b.Source.MediaType] {
			out = append(out, foundImage{toolUseID: tool, mime: b.Source.MediaType, data: b.Source.Data})
		}
	}
	for _, b := range blocks {
		switch b.Type {
		case "image":
			take(b, "")
		case "tool_result":
			inner, _ := decodeBlocks(b.Content)
			for _, ib := range inner {
				take(ib, b.ToolUseID)
			}
		}
	}
	return out
}

// imageContent is where a record keeps its images.
func imageContent(e rawEntry) json.RawMessage {
	if e.Type == "attachment" {
		var a struct {
			Prompt json.RawMessage `json:"prompt"`
		}
		_ = decodeTolerant(e.Attachment, &a)
		return a.Prompt
	}
	return e.Message.Content
}

// registerImages names the images of the record being applied: the user's
// own, and the ones each tool result holds.
func (st *transcriptState) registerImages(e rawEntry, content json.RawMessage) ([]proto.ImageRef, map[string][]proto.ImageRef) {
	found := imagesIn(content)
	if len(found) == 0 || e.UUID == "" {
		return nil, nil
	}
	var user []proto.ImageRef
	tools := map[string][]proto.ImageRef{}
	for i, f := range found {
		id := e.UUID + "/" + strconv.Itoa(i)
		loc := st.line
		loc.index = i
		st.images[id] = loc
		ref := proto.ImageRef{ID: id, Mime: f.mime, Size: len(f.data) * 3 / 4}
		if f.toolUseID == "" {
			user = append(user, ref)
		} else {
			tools[f.toolUseID] = append(tools[f.toolUseID], ref)
		}
	}
	return user, tools
}

var errNoImage = errors.New("image not found")

// LoadImage returns one image of a session's conversation (mime, base64).
func (p *Provider) LoadImage(ctx context.Context, ref providers.SessionRef, id string) (string, string, error) {
	p.mu.Lock()
	st := p.transcripts[ref.MoaID]
	p.mu.Unlock()
	if st == nil {
		return "", "", errNoImage
	}
	st.mu.Lock()
	loc, ok := st.images[id]
	path := st.path
	st.mu.Unlock()
	if !ok {
		return "", "", errNoImage
	}
	f, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	line := make([]byte, loc.length)
	if _, err := f.ReadAt(line, loc.offset); err != nil && !errors.Is(err, io.EOF) {
		return "", "", err
	}
	var e rawEntry
	if !decodeTolerant(line, &e) {
		return "", "", errNoImage
	}
	found := imagesIn(imageContent(e))
	if loc.index >= len(found) {
		return "", "", errNoImage
	}
	img := found[loc.index]
	if len(img.data) > maxImageData {
		return "", "", errors.New("image too large to show")
	}
	return img.mime, img.data, nil
}
