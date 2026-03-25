(() => {
    let api;
    htmx.registerExtension("menu-sync", {
        init: (internalAPI) => {
            api = internalAPI;
            console.log("✅ [Menu-Sync] 扩展已加载");
        },

        // 在 HTMX 准备交换内容之前或之后处理触发器
        htmx_after_request: (elt, detail) => {
            const serverResponse = detail.ctx?.response;
            if (!serverResponse) return;

            // 获取 HX-Trigger 响应头
            const triggerHeader = serverResponse.headers.get("HX-Trigger") || 
                                 serverResponse.headers.get("hx-trigger");
            
            if (!triggerHeader) return;

            try {
                const triggers = JSON.parse(triggerHeader);
                // 检查是否存在 updateMenu 事件
                if (triggers.updateMenu) {
                    const activeMenu = triggers.updateMenu;
                    console.log("🎯 [Menu-Sync] 匹配到菜单更新:", activeMenu);
                    
                    // 执行更新逻辑
                    document.querySelectorAll("#sidebar a").forEach(a => {
                        const menuId = a.getAttribute("data-menu");
                        if (menuId) {
                            const isMatch = menuId === activeMenu;
                            a.classList.toggle("active", isMatch);
                            // 如果你用了 DaisyUI 或 Tailwind 的特定类，也可以在这里加
                        }
                    });
                }
            } catch (e) {
                // 忽略非 JSON 格式的触发器（有些触发器只是纯字符串）
            }
        }
    });
})();