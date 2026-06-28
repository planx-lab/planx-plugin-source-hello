package plugin

import (
	"context"
	"encoding/json"
	"io"

	"github.com/planx-lab/planx-sdk-go/sdk"
)

type Config struct {
	Message string `json:"message"`
	// Count is the number of batches to emit before signaling end-of-stream
	// via io.EOF. Defaults to 3 when unset or non-positive. A finite source is
	// required so the DAG runtime can reach SUCCEEDED (runDAG waits on all
	// source goroutines via wg.Wait).
	Count int `json:"count"`
}

type Source struct {
	msg   string
	count int
	sent  int
}

func New() sdk.SourceSPI {
	return &Source{}
}

func (s *Source) Init(ctx context.Context, cfg []byte) error {
	if len(cfg) > 0 {
		var c Config
		if err := json.Unmarshal(cfg, &c); err != nil {
			return err
		}
		s.msg = c.Message
		s.count = c.Count
	}
	if s.count <= 0 {
		s.count = 3
	}
	return nil
}

func (s *Source) ReadBatch() (sdk.Batch, error) {
	if s.msg == "" {
		s.msg = "Hello Planx 4.0"
	}
	if s.sent >= s.count {
		return nil, io.EOF
	}
	s.sent++
	return map[string]string{"message": s.msg}, nil
}

func (s *Source) Close() error {
	return nil
}
