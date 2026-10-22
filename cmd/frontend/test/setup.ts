// 测试环境桩。
// happy-dom 已原生提供 localStorage / navigator / location / Headers，
// 因此无需像 docs/coverage-node.md 中那样手写存储桩。
// 这里只做噪音控制：被测源码（htmx 扩展）有大量 console.log 探针，
// 会淹没 vitest 输出；console.error 保留可见，避免掩盖真实问题。
console.debug = () => {}
console.log = () => {}
