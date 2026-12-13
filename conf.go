package AossGoSdk

// baseUrl 是 V3 各客户端在未显式传入 endpoint 时使用的默认服务地址。
// V1/V2 客户端已移除，地址只保留这一份，需要换域名请在 NewV3* 里传 endpoint。
var baseUrl = "https://upload.tuuz.cc:433"
