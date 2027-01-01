package analytics

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// largestHit is the most a hit may weigh, in bytes; the beacon sends a
// few hundred.
const largestHit = 8 << 10

// Receiver serves the address Beacon sends to: it reads each hit and
// gives it to record, such as to store it, then answers with no content.
// Mount it on the server that serves the site, at the same address:
//
//	http.Handle("/analytics/hit", AnalyticsReceiver(func(request *http.Request, hit AnalyticsHit) {
//		store.Add(hit)
//	}))
//
// A request that is not a POST is refused, and a body that is not a hit
// is answered with Bad Request. Receiver keeps nothing itself; what the
// request carries beside the hit, such as the visitor's IP address, is
// yours to leave unstored.
func Receiver(record func(request *http.Request, hit Hit)) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", http.MethodPost)
			http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		var payload hitPayload
		if err := json.NewDecoder(io.LimitReader(request.Body, largestHit)).Decode(&payload); err != nil {
			http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		hit, valid := payload.hit(time.Now())
		if !valid {
			http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		record(request, hit)
		writer.WriteHeader(http.StatusNoContent)
	})
}
