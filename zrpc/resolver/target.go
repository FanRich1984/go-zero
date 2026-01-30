package resolver

import (
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/zrpc/resolver/internal"
)

// BuildDirectTarget returns a string that represents the given endpoints with direct schema.
func BuildDirectTarget(endpoints []string) string {
	return fmt.Sprintf("%s:///%s", internal.DirectScheme,
		strings.Join(endpoints, internal.EndpointSep))
}

// BuildDiscovTarget returns a string that represents the given endpoints with discov schema.
func BuildDiscovTarget(endpoints []string, key string) string {
	// 如果key已经以"/"开头，直接拼接；否则添加"/"分隔符
	if strings.HasPrefix(key, "/") {
		return fmt.Sprintf("%s://%s%s", internal.EtcdScheme,
			strings.Join(endpoints, internal.EndpointSep), key)
	}
	return fmt.Sprintf("%s://%s/%s", internal.EtcdScheme,
		strings.Join(endpoints, internal.EndpointSep), key)
}
