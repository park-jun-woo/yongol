//ff:func feature=tangdown type=accessor control=sequence
//ff:what Set.FramingOps — yongol/async의 Frames를 부르는 업무 이름들. 같은 앱의 다른 업무를 거쳐 부르는 것도 센다
package tangdown

// FramingOps returns the names of the endpoints of s that take the frames
// of a WebSocket client (yongol/async.Frames), themselves or through
// another endpoint of services/: they run as long as the connection.
func (s *Set) FramingOps() map[string]bool {
	return s.opsReaching(func(c endpointCall) bool { return c.Frames })
}
