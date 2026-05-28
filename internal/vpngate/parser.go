package vpngate

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/veirt/gatevpn/internal/openvpn"
)

const expectedColumns = 15

func ParseCSV(data []byte) ([]Server, error) {
	var rows []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "*") || strings.HasPrefix(line, "#") {
			continue
		}
		rows = append(rows, line)
	}

	reader := csv.NewReader(bytes.NewBufferString(strings.Join(rows, "\n")))
	reader.FieldsPerRecord = -1
	var servers []Server
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("parse VPN Gate CSV: %w", err)
		}

		if len(record) < expectedColumns {
			continue
		}

		server := serverFromRecord(record)
		if strings.TrimSpace(server.OpenVPNConfigBase64) == "" {
			continue
		}

		server.OpenVPN = metadataFromBase64(server.OpenVPNConfigBase64)
		servers = append(servers, server)
	}

	return servers, nil
}

func serverFromRecord(r []string) Server {
	return Server{
		HostName:            r[0],
		IP:                  r[1],
		Score:               parseInt64(r[2]),
		PingMillis:          int(parseInt64(r[3])),
		SpeedBps:            parseInt64(r[4]),
		CountryLong:         r[5],
		CountryShort:        r[6],
		NumVPNSessions:      int(parseInt64(r[7])),
		UptimeSeconds:       parseInt64(r[8]),
		TotalUsers:          parseInt64(r[9]),
		TotalTrafficBytes:   parseInt64(r[10]),
		LogType:             r[11],
		Operator:            r[12],
		Message:             r[13],
		OpenVPNConfigBase64: r[14],
	}
}

func metadataFromBase64(encoded string) OpenVPNMetadata {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return OpenVPNMetadata{}
	}

	meta := openvpn.ExtractMetadata(string(decoded))
	remote := strings.Fields(meta["remote"])
	result := OpenVPNMetadata{
		Protocol: strings.ToLower(meta["proto"]),
		Cipher:   meta["cipher"],
		Auth:     meta["auth"],
	}

	if len(remote) >= 1 {
		result.RemoteHost = remote[0]
	}

	if len(remote) >= 2 {
		result.RemotePort = remote[1]
	}

	return result
}

func parseInt64(value string) int64 {
	parsed, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	return parsed
}
