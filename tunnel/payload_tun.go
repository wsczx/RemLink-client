package tunnel

import (
	"runtime"

	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/utils"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var offset = 0 // reserve space for header

func setupTun(cSess *session.ConnSession) error {
	switch runtime.GOOS {
	case "windows":
		cSess.TunName = "RemLink"
	case "darwin":
		cSess.TunName = "utun"
		offset = 4
	default:
		cSess.TunName = "remlink"
	}
	dev, err := CreateTUN(cSess.TunName, cSess.MTU)
	if err != nil {
		base.Error("failed to creates a new tun interface")
		return err
	}
	if runtime.GOOS == "darwin" {
		cSess.TunName, _ = dev.Name()
	}

	base.Debug("tun device:", cSess.TunName)
	NativeTunDevice = dev.(*NativeTun)

	// 不可并行
	err = ConfigInterface(cSess)
	if err != nil {
		_ = dev.Close()
		return err
	}

	go tunToPayloadOut(dev, cSess) // read from apps
	go payloadInToTun(dev, cSess)  // write to apps
	return nil
}

// Step 3
// 网络栈将应用数据包转给 tun 后，该函数从 tun 读取数据包，放入 cSess.PayloadOutTLS 或 cSess.PayloadOutDTLS
// 之后由 payloadOutTLSToServer 或 payloadOutDTLSToServer 调整格式，发送给服务端
func tunToPayloadOut(dev Device, cSess *session.ConnSession) {
	// tun 设备读错误
	defer func() {
		base.Info("tun to payloadOut exit")
		_ = dev.Close()
	}()
	var (
		err error
		n   int
	)

	for {
		// 从池子申请一块内存，存放到 PayloadOutTLS 或 PayloadOutDTLS，在 payloadOutTLSToServer 或 payloadOutDTLSToServer 中释放
		// 由 payloadOutTLSToServer 或 payloadOutDTLSToServer 添加 header 后发送出去
		pl := getPayloadBuffer()
		n, err = dev.Read(pl.Data, offset) // 如果 tun 没有 up，会在这等待
		if err != nil {
			base.Error("tun to payloadOut error:", err)
			return
		}

		// 更新数据长度
		pl.Data = (pl.Data)[offset : offset+n]

		// base.Debug("tunToPayloadOut")
		// if base.Cfg.LogLevel == "Debug" {
		//     src, srcPort, dst, dstPort := utils.ResolvePacket(pl.Data)
		//     if dst == "8.8.8.8" {
		//         base.Debug("client from", src, srcPort, "request target", dst, dstPort)
		//     }
		// }

		dSess := cSess.DSess
		if cSess.DtlsConnected.Load() {
			select {
			case cSess.PayloadOutDTLS <- pl:
			case <-dSess.CloseChan:
			}
		} else {
			select {
			case cSess.PayloadOutTLS <- pl:
			case <-cSess.CloseChan:
				return
			}
		}
	}
}

// Step 22
// 读取 tlsChannel、dtlsChannel 放入 cSess.PayloadIn 的数据包（由服务端返回，已调整格式），写入 tun，网络栈交给应用
func payloadInToTun(dev Device, cSess *session.ConnSession) {
	// tun 设备写错误或者cSess.CloseChan
	defer func() {
		base.Info("payloadIn to tun exit")
		if !cSess.Sess.ActiveClose {
			ResetRoutes(cSess) // 如果 tun 没有创建成功，也不会调用 SetRoutes
		}
		// 可能由写错误触发，和 tunToPayloadOut 一起，只要有一处确保退出 cSess 即可，否则 tls 不会退出
		// 如果由外部触发，cSess.Close() 因为使用 sync.Once，所以没影响
		cSess.Close()
		_ = dev.Close()
	}()

	var (
		err error
		pl  *session.Payload
	)

	for {
		select {
		case pl = <-cSess.PayloadIn:
		case <-cSess.CloseChan:
			return
		}

		// 只有当使用域名分流且返回数据包为 DNS 时才进一步分析，少建几个协程
		// 注意：ResolvePacket/gopacket 按 IPv4 解析，v6 包必须跳过（域名分流仅作用于 v4）
		if cSess.DynamicSplitTunneling && len(pl.Data) > 0 && pl.Data[0]>>4 == 4 {
			_, srcPort, _, _ := utils.ResolvePacket(pl.Data)
			if srcPort == 53 {
				pkt := append([]byte(nil), pl.Data...)
				go dynamicSplitRoutes(pkt, cSess)
			}
		}
		// base.Debug("payloadInToTun")
		// if base.Cfg.LogLevel == "Debug" {
		//     src, srcPort, dst, dstPort := utils.ResolvePacket(pl.Data)
		//     if src == "8.8.8.8" {
		//         base.Debug("target from", src, srcPort, "response to client", dst, dstPort)
		//     }
		// }

		if offset > 0 {
			expand := make([]byte, offset+len(pl.Data))
			copy(expand[offset:], pl.Data)
			_, err = dev.Write(expand, offset)
		} else {
			_, err = dev.Write(pl.Data, offset)
		}

		if err != nil {
			base.Error("payloadIn to tun error:", err)
			return
		}

		// 释放由 serverToPayloadIn 申请的内存
		putPayloadBuffer(pl)
	}
}

func dynamicSplitRoutes(data []byte, cSess *session.ConnSession) {
	packet := gopacket.NewPacket(data, layers.LayerTypeIPv4, gopacket.Default)
	dnsLayer := packet.Layer(layers.LayerTypeDNS)
	if dnsLayer != nil {
		dns, _ := dnsLayer.(*layers.DNS)
		if len(dns.Questions) == 0 {
			return
		}

		query := string(dns.Questions[0].Name)
		// base.Debug("Query:", query)

		if utils.HasSuffixIn(cSess.DynamicSplitIncludeDomains, query) {
			// 分析流量后才知道请求的域名，即使已经设置路由，仍然需要分析流量，不可避免的 overhead
			if _, ok := cSess.DynamicSplitIncludeResolved.Load(query); !ok && dns.ANCount > 0 {
				var answers []string
				for _, v := range dns.Answers {
					// log.Printf("DNS Answer: %+v", v)
					if v.Type == layers.DNSTypeA {
						// fmt.Println("Name:", string(v.Name)) // cname, canonical name
						// base.Debug("Address:", v.IP.String())
						answers = append(answers, v.IP.String())
					}
				}
				if len(answers) > 0 {
					cSess.DynamicSplitIncludeResolved.Store(query, answers)
					DynamicAddIncludeRoutes(answers)
				}
			}
		} else if utils.HasSuffixIn(cSess.DynamicSplitExcludeDomains, query) {
			if _, ok := cSess.DynamicSplitExcludeResolved.Load(query); !ok && dns.ANCount > 0 {
				var answers []string
				for _, v := range dns.Answers {
					// log.Printf("DNS Answer: %+v", v)
					if v.Type == layers.DNSTypeA {
						// fmt.Println("Name:", string(v.Name)) // cname, canonical name
						// base.Debug("Address:", v.IP.String())
						answers = append(answers, v.IP.String())
					}
				}
				if len(answers) > 0 {
					cSess.DynamicSplitExcludeResolved.Store(query, answers)
					DynamicAddExcludeRoutes(answers)
				}
			}
		}
	}
}
