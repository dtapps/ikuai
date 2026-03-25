(() => {
    let api;
    htmx.registerExtension("auth-sig", {
        init: (internalAPI) => {
            api = internalAPI;
            console.log("✅ [HTMX4] 扩展已初始化");
        },

        // HTMX 4 的配置钩子，注意参数层级
        htmx_config_request: (elt, detail) => {
            try {
                // HTMX 4 的 Request 对象在 detail.ctx.request
                const request = detail.ctx?.request;
                if (!request) return;

                const sig = localStorage.getItem("hx-global-sig");
                if (sig) {
                    // 必须在 request.headers 上操作
                    request.headers = request.headers || {};
                    request.headers["HX-If-Match"] = sig;
                    console.log("🚀 [HTMX4] 指纹注入成功:", sig);
                }
            } catch (err) {
                console.error("❌ [HTMX4] config_request 失败:", err);
            }
        },

        htmx_after_request: (elt, detail) => {
            try {
                const res = detail.ctx?.response;
                if (!res) return;

                // 标准 Fetch Headers 对象获取方式
                const newSig = res.headers.get("HX-Content-Sig") || res.headers.get("hx-content-sig");
                
                if (res.status === 200 && newSig) {
                    localStorage.setItem("hx-global-sig", newSig);
                    console.log("💾 [HTMX4] 收到 200, 指纹已更新");
                } else if (res.status === 204) {
                    console.log("🤐 [HTMX4] 收到 204, 保持现状");
                }
            } catch (err) {
                console.error("❌ [HTMX4] after_request 失败:", err);
            }
        }
    });
})();