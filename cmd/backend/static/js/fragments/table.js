/**
 * 同步监控页面的按钮选中状态
 * @param {string|number} currentID 当前选中的账号 ID
 * @param {string} themeKey 颜色主题 Key (如: 'emerald' 或 'sky')
 */
function syncAccountButtons(currentID, themeKey) {
    const id = String(currentID);
    // 动态拼接类名，例如：account-btn-emerald
    const specialClass = `account-btn-${themeKey}`;

    document.querySelectorAll('.account-btn').forEach(btn => {
        // 1. 先移除所有可能的激活状态类
        btn.classList.remove('account-btn-active', 'account-btn-emerald', 'account-btn-sky');

        // 2. 解析按钮对应的 ID
        const hxGet = btn.getAttribute('hx-get');
        if (!hxGet) return;

        try {
            const url = new URL(hxGet, window.location.origin);
            const btnId = url.searchParams.get('account_id');

            if (btnId === id) {
                if (id === "0") {
                    // 全部聚合按钮：使用拼接出的特殊颜色类
                    btn.classList.add(specialClass);
                } else {
                    // 普通账号按钮：使用通用灰色高亮
                    btn.classList.add('account-btn-active');
                }
            }
        } catch (e) {
            console.error("Failed to parse hx-get URL:", e);
        }
    });
}

// 挂载到全局片段对象
window.fragments = window.fragments || {};
if (!window.fragments.table) {
    window.fragments.table = { syncAccountButtons };
}