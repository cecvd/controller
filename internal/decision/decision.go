package decision

import "github.com/fingernailz/controller/internal/store"

// Video model and capacity constants used by the planned joint policy.
const (
	ChunkDurationSeconds = 4
	ChunksPerClip        = 30
	MaxQueueLength       = 100
	OverloadQueueRatio   = 0.80
)

// BitrateLevels lists the supported bitrate rungs in kbps, ordered lowest to highest.
var BitrateLevels = []int{500, 1000, 2000, 4000}

// Request describes an incoming video chunk request.
type Request struct {
	HomeEdge         string
	ClipID           string
	ChunkIndex       int
	RequestedBitrate int
	LastBitrate      int
}

// Planned joint policy (not yet implemented):
//
// For each chunk request, using a global snapshot of all four edges (queue_len,
// cpu_util, and each edge's cache summary), the controller will jointly decide
// the serving edge and bitrate among four options:
//  1. Serve locally at the requested bitrate if the home edge holds the chunk
//     and is not overloaded.
//  2. Serve a lower cached bitrate locally to avoid a cache miss or deadline miss.
//  3. Redirect directly to a neighbor edge that holds the chunk and has spare
//     capacity.
//  4. Fetch from the origin server as a last resort.
//
// Policy constraints:
//   - An edge is considered overloaded when queue_len > 80 (80% of 100 requests).
//   - Bitrate may move at most one rung in BitrateLevels between consecutive chunks
//     (500, 1000, 2000, 4000 kbps; 4-second chunks; 30 chunks per clip).
//   - Edges always fetch video directly from neighbors or origin, never through
//     the controller.
//
// Evaluation baselines to compare against:
//   - local-only routing
//   - round-robin routing

// ChooseEdge returns which edge should serve request.
// Stub: always returns the request's home edge.
func ChooseEdge(request Request, state map[string]store.EdgeState) string {
	_ = state
	return request.HomeEdge
}

// ChooseBitrate returns which bitrate (in kbps) should be served for request.
// Stub: always returns the requested bitrate.
func ChooseBitrate(request Request, state map[string]store.EdgeState) int {
	_ = state
	return request.RequestedBitrate
}
