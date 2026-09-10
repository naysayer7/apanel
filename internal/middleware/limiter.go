package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

type IpRecord struct {
	Count         uint
	FromTimestamp int64
}

type Limiter struct {
	ipMap                  map[string]IpRecord
	mtx                    sync.Mutex
	maxRequestsPerInterval uint
	interval               time.Duration
}

func MakeLimiter(maxRequestsPerSecond uint, interval time.Duration) *Limiter {
	return &Limiter{
		ipMap:                  make(map[string]IpRecord),
		maxRequestsPerInterval: maxRequestsPerSecond,
		interval:               interval,
	}
}

func (limiter *Limiter) Middleware(next RequestHandler) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		currentTime := time.Now().UnixNano()
		ip, _, _ := strings.Cut(r.RemoteAddr, ":")
		limiter.mtx.Lock()
		ipRecord, exists := limiter.ipMap[ip]
		if !exists {
			limiter.ipMap[ip] = IpRecord{
				Count:         1,
				FromTimestamp: currentTime,
			}
			ipRecord = limiter.ipMap[ip]
		} else if currentTime-ipRecord.FromTimestamp > int64(limiter.interval) {

			limiter.ipMap[ip] = IpRecord{
				Count:         1,
				FromTimestamp: currentTime,
			}
		} else {
			limiter.ipMap[ip] = IpRecord{
				Count:         ipRecord.Count + 1,
				FromTimestamp: ipRecord.FromTimestamp,
			}
		}
		ipRecord = limiter.ipMap[ip]
		if ipRecord.Count > limiter.maxRequestsPerInterval {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			limiter.mtx.Unlock()
			return
		}
		limiter.mtx.Unlock()
		next(w, r)
	}
}
