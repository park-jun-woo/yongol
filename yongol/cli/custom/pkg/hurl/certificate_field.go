//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what certificateField — certificate 쿼리 속성("Subject" "Issuer" "Start-Date" "Expire-Date" "Serial-Number")
package hurl

// certificateFields are the attributes of the certificate query.
var certificateFields = []string{"Subject", "Issuer", "Start-Date", "Expire-Date", "Serial-Number"}

// certificateField reads a quoted certificate attribute name.
func certificateField(r *reader) (Value, *parseError) {
	pos := r.here()
	if err := literal(r, "\""); err != nil {
		return Value{}, err
	}
	for _, f := range certificateFields {
		if tryLiteral(r, f+"\"") == nil {
			return literalValue(pos, f), nil
		}
	}
	return Value{}, &parseError{pos: r.here(), kind: errExpecting, arg: "Field <Subject>, <Issuer>, <Start-Date>, <Expire-Date> or <Serial-Number>"}
}
