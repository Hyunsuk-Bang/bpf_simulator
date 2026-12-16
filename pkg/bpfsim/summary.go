package bpfsim

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

// PacketSummary is the one-line description of a packet shown in the packet
// list, in the spirit of Wireshark's columns.
type PacketSummary struct {
	Time        string // seconds since the first packet in the capture
	Source      string
	Destination string
	Protocol    string
	Length      int // bytes on the wire
	Info        string
}

func summarize(p gopacket.Packet, start time.Time) PacketSummary {
	md := p.Metadata()
	s := PacketSummary{Length: md.Length}
	if s.Length == 0 {
		s.Length = len(p.Data())
	}
	if !start.IsZero() && !md.Timestamp.IsZero() {
		s.Time = fmt.Sprintf("%.6f", md.Timestamp.Sub(start).Seconds())
	}

	if eth, ok := p.Layer(layers.LayerTypeEthernet).(*layers.Ethernet); ok {
		s.Source, s.Destination = eth.SrcMAC.String(), eth.DstMAC.String()
		s.Protocol = eth.EthernetType.String()
	}

	if arp, ok := p.Layer(layers.LayerTypeARP).(*layers.ARP); ok {
		src, dst := net.IP(arp.SourceProtAddress), net.IP(arp.DstProtAddress)
		s.Protocol = "ARP"
		if arp.Operation == layers.ARPRequest {
			s.Info = fmt.Sprintf("Who has %s? Tell %s", dst, src)
		} else {
			s.Info = fmt.Sprintf("%s is at %s", src, net.HardwareAddr(arp.SourceHwAddress))
		}
		return s
	}

	if ip4, ok := p.Layer(layers.LayerTypeIPv4).(*layers.IPv4); ok {
		s.Source, s.Destination = ip4.SrcIP.String(), ip4.DstIP.String()
		s.Protocol, s.Info = "IPv4", ip4.Protocol.String()
	} else if ip6, ok := p.Layer(layers.LayerTypeIPv6).(*layers.IPv6); ok {
		s.Source, s.Destination = ip6.SrcIP.String(), ip6.DstIP.String()
		s.Protocol, s.Info = "IPv6", ip6.NextHeader.String()
	}

	switch {
	case p.Layer(layers.LayerTypeTCP) != nil:
		tcp := p.Layer(layers.LayerTypeTCP).(*layers.TCP)
		s.Protocol = "TCP"
		s.Info = fmt.Sprintf("%d → %d [%s] Len=%d", tcp.SrcPort, tcp.DstPort, tcpFlags(tcp), len(tcp.Payload))
	case p.Layer(layers.LayerTypeUDP) != nil:
		udp := p.Layer(layers.LayerTypeUDP).(*layers.UDP)
		s.Protocol = "UDP"
		s.Info = fmt.Sprintf("%d → %d Len=%d", udp.SrcPort, udp.DstPort, len(udp.Payload))
	case p.Layer(layers.LayerTypeICMPv4) != nil:
		s.Protocol = "ICMP"
		s.Info = p.Layer(layers.LayerTypeICMPv4).(*layers.ICMPv4).TypeCode.String()
	case p.Layer(layers.LayerTypeICMPv6) != nil:
		s.Protocol = "ICMPv6"
		s.Info = p.Layer(layers.LayerTypeICMPv6).(*layers.ICMPv6).TypeCode.String()
	}
	return s
}

func tcpFlags(t *layers.TCP) string {
	var f []string
	for _, flag := range []struct {
		set  bool
		name string
	}{{t.SYN, "SYN"}, {t.FIN, "FIN"}, {t.RST, "RST"}, {t.PSH, "PSH"}, {t.ACK, "ACK"}, {t.URG, "URG"}} {
		if flag.set {
			f = append(f, flag.name)
		}
	}
	return strings.Join(f, ", ")
}
