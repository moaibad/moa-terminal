package transcript

import (
	"context"
	"encoding/json"
	"fmt"

	"moa/core/providers"
	"moa/daemon/rpc"
	"moa/proto"
)

// imageLoader is a provider whose chat blocks name images (proto.ImageRef)
// that are fetched one at a time when shown, so transcript snapshots stay
// small. Only the claude provider has them so far.
type imageLoader interface {
	LoadImage(ctx context.Context, ref providers.SessionRef, id string) (mime, data string, err error)
}

// registerImages adds "transcript.image"; Register calls it.
func (m *Module) registerImages(r *rpc.Router) {
	r.Handle("transcript.image", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.TranscriptImageRequest](data)
		if err != nil {
			return nil, err
		}
		s, ok := m.sessions.Get(req.SessionID)
		if !ok {
			return nil, fmt.Errorf("session not found")
		}
		il, ok := s.Provider().(imageLoader)
		if !ok {
			return nil, fmt.Errorf("images are not supported for this provider")
		}
		mime, b64, err := il.LoadImage(ctx, s.Ref(), req.ImageID)
		if err != nil {
			return nil, err
		}
		return proto.TranscriptImage{Mime: mime, Data: b64}, nil
	})
}
