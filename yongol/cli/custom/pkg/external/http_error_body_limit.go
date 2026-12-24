//ff:type feature=external type=model
//ff:what httpErrorBodyLimit — URL 원본을 못 받았을 때 오류에 넣는 응답 본문 최대 바이트
package external

// httpErrorBodyLimit bounds the body snippet put in the error of a failed
// HTTP(S) source fetch.
const httpErrorBodyLimit = 1024
