package tunnel

import (
	"sync"

	"remlink-client/session"
)

const BufferSize = 2048

// pool 实际数据缓冲区，缓冲区的容量由 golang 自动控制，PayloadIn 等通道只是个内存地址列表
var pool = sync.Pool{
	New: func() any {
		b := make([]byte, BufferSize)
		pl := session.Payload{
			Type: session.PTypeData,
			Data: b,
		}
		return &pl
	},
}

func getPayloadBuffer() *session.Payload {
	pl := pool.Get().(*session.Payload)
	return pl
}

func putPayloadBuffer(pl *session.Payload) {
	// DPD-REQ、KEEPALIVE 等数据
	if cap(pl.Data) != BufferSize {
		// base.Debug("payload is:", pl.Data)
		return
	}

	pl.Type = session.PTypeData
	pl.Data = pl.Data[:BufferSize]
	pool.Put(pl)
}
