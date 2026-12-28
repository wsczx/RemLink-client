package tunnel

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/binary"
	"io"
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
	dead := time.Duration(max(cSess.TLSDpdTime+5, 30)) * time.Second

	go payloadOutTLSToServer(conn, cSess)

	// Step 21 serverToPayloadIn
	// TLS 是字节流，按 CSTP 头逐帧重组，不把单次 Read 当作一帧
	var hdr [8]byte
	for {
		_ = conn.SetReadDeadline(time.Now().Add(dead))
		if _, err := io.ReadFull(bufR, hdr[:]); err != nil {
			base.Error("tls server to payloadIn error:", err)
			return
		}
		if !bytes.Equal(hdr[:4], session.Header[:4]) || hdr[7] != 0 {
			base.Error("tls invalid frame header")
			return
		}
		dataLen := binary.BigEndian.Uint16(hdr[4:6])

		pl := getPayloadBuffer()
		if int(dataLen) > cap(pl.Data) {
			putPayloadBuffer(pl)
			pl = &session.Payload{Type: session.PTypeData, Data: make([]byte, dataLen)}
		}
		if _, err := io.ReadFull(bufR, pl.Data[:dataLen]); err != nil {
			putPayloadBuffer(pl)
			base.Error("tls read frame body error:", err)
			return
		}
		cSess.Stat.BytesReceived.Add(uint64(dataLen) + 8)

		// https://datatracker.ietf.org/doc/html/draft-mavrogiannopoulos-openconnect-03#section-2.2
		switch hdr[6] {
		case session.PTypeData:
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
			cSess.Sess.MarkServerClose()
			return // defer 里 cSess.Close() 会触发 CloseChan，上层据 ServerClose 判定不盲目重连
		case session.PTypeReconfigure:
			putPayloadBuffer(pl)
			base.Info("tls receive RECONFIGURE, reconnecting with existing token")
			cSess.Sess.MarkReconfigure()
			return
		case session.PTypeKeepalive:
			base.Debug("tls receive KEEPALIVE")
			putPayloadBuffer(pl)
		default:
			putPayloadBuffer(pl)
		}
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
		cSess.Stat.BytesSent.Add(uint64(bytesSent))

		// 释放由 tunToPayloadOut 申请的内存
		putPayloadBuffer(pl)
	}
}
