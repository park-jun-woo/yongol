//ff:func feature=asyncapi type=rule control=iteration dimension=2
//ff:what reader.readFrames — 채널의 receive 메시지를 둘씩 견주어 가르는 const 속성을 모은다. 가를 수 없으면 AAV-011
package asyncapi

// readFrames fills ch.Frames. The specification wants every message on a
// channel to match exactly one message object; two receive messages are
// told apart by a property both require with different const values.
func (r *reader) readFrames(ch *Channel) {
	var tells []map[string]bool
	for _, op := range r.doc.Receives() {
		if op.Channel != ch {
			continue
		}
		mine := map[string]bool{}
		for i, f := range ch.Frames {
			names := differences(f.Message.Payload, op.Message().Payload)
			if len(names) == 0 {
				r.diags = append(r.diags, frameDiagnostic(f.Operation, op))
			}
			mark(names, tells[i], mine)
		}
		ch.Frames = append(ch.Frames, Frame{Operation: op, Message: op.Message()})
		tells = append(tells, mine)
	}
	for i := range ch.Frames {
		ch.Frames[i].Signature = signature(ch.Frames[i].Message.Payload, tells[i])
	}
}
