package tunnel

import (
	"bufio"
	"crypto/tls"
	"encoding/binary"
	"net/http"
	"time"

	"remlink-client/base"
	"remlink-client/session"
)

// 复用已有的 tls.Conn 和对应的 bufR
func tlsChannel(conn *tls.Conn, bufR *bufio.Reader, cSess *session.ConnSession, resp *http.Response) {
	defer func() {
		base.Info("tls channel exit")
		resp.Body.Close()
		_ = conn.Close()
		cSess.Close()
	}()
	var (
		err           error
		bytesReceived int
		dataLen       uint16
		dead          = time.Duration(cSess.TLSDpdTime+5) * time.Second
	)

	go payloadOutTLSToServer(conn, cSess)

	// Step 21 serverToPayloadIn
	// 读取服务器返回的数据，调整格式，放入 cSess.PayloadIn
	for {
		// 重置超时限制
		if cSess.ResetTLSReadDead.Load() {
			_ = conn.SetReadDeadline(time.Now().Add(dead))
			cSess.ResetTLSReadDead.Store(false)
		}

		pl := getPayloadBuffer()                // 从池子申请一块内存，存放去除头部的数据包到 PayloadIn，在 payloadInToTun 中释放
		bytesReceived, err = bufR.Read(pl.Data) // 服务器没有数据返回时，会阻塞
		if err != nil {
			base.Error("tls server to payloadIn error:", err)
			return
		}

		if bytesReceived < 8 {
			putPayloadBuffer(pl)
			base.Warn("tls short frame:", bytesReceived)
			continue
		}
		// https://datatracker.ietf.org/doc/html/draft-mavrogiannopoulos-openconnect-03#section-2.2
		switch pl.Data[6] {
		case session.PTypeData:
			dataLen = binary.BigEndian.Uint16(pl.Data[4:6])
			if int(dataLen)+8 > bytesReceived {
				putPayloadBuffer(pl)
				base.Warn("tls invalid frame length:", dataLen, " received:", bytesReceived)
				continue
			}
			copy(pl.Data, pl.Data[8:8+dataLen])
			pl.Data = pl.Data[:dataLen]

			select {
			case cSess.PayloadIn <- pl:
			case <-cSess.CloseChan:
				putPayloadBuffer(pl)
				return
			}
		case session.PTypeDPDResp:
			base.Debug("tls receive DPD-RESP")
			putPayloadBuffer(pl)
		case session.PTypeDPDReq:
			pl.Type = session.PTypeDPDResp
			select {
			case cSess.PayloadOutTLS <- pl:
			case <-cSess.CloseChan:
				putPayloadBuffer(pl)
				return
			}
		case session.PTypeDisconnect:
			putPayloadBuffer(pl)
			base.Warn("tls receive DISCONNECT, server closed the session")
			session.Sess.ServerClose = true
			return // defer 里 cSess.Close() 会触发 CloseChan，上层据 ServerClose 判定不盲目重连
		case session.PTypeReconfigure:
			putPayloadBuffer(pl)
			base.Info("tls receive RECONFIGURE, reconnecting with existing token")
			session.Sess.Reconfigure = true
			return
		case session.PTypeKeepalive:
			base.Debug("tls receive KEEPALIVE")
			putPayloadBuffer(pl)
		default:
			putPayloadBuffer(pl)
		}
		cSess.Stat.BytesReceived += uint64(bytesReceived)
	}
}

func payloadOutTLSToServer(conn *tls.Conn, cSess *session.ConnSession) {
	defer func() {
		base.Info("tls payloadOut to server exit")
		_ = conn.Close()
		cSess.Close()
	}()

	var (
		err       error
		bytesSent int
		pl        *session.Payload
	)

	for {
		select {
		case pl = <-cSess.PayloadOutTLS:
		case <-cSess.CloseChan:
			return
		}

		// base.Debug("tls payloadOut to server", "Type", pl.Type)
		if pl.Type == session.PTypeData {
			// 获取数据长度
			l := len(pl.Data)
			if l+8 > cap(pl.Data) {
				putPayloadBuffer(pl)
				continue
			}
			// 先扩容 +8
			pl.Data = pl.Data[:l+8]
			// 数据后移
			copy(pl.Data[8:], pl.Data)
			// 添加头信息
			copy(pl.Data[:8], session.Header)
			// 更新头长度
			binary.BigEndian.PutUint16(pl.Data[4:6], uint16(l))
		} else {
			pl.Data = append(pl.Data[:0], session.Header...)
			// 设置头类型
			pl.Data[6] = pl.Type
		}
		bytesSent, err = conn.Write(pl.Data)
		if err != nil {
			base.Error("tls payloadOut to server error:", err)
			return
		}
		cSess.Stat.BytesSent += uint64(bytesSent)

		// 释放由 tunToPayloadOut 申请的内存
		putPayloadBuffer(pl)
	}
}
