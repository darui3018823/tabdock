// 2025 TabDock: darui3018823 All rights reserved.
// All works created by darui3018823 associated with this repository are the intellectual property of darui3018823.
// Packages and other third-party materials used in this repository are subject to their respective licenses and copyrights.
// This code Version: 5.4.1-status-r1

function checkApi(endpoint, labelId, method = "HEAD") {
    const start = performance.now();
    fetch(endpoint, { method })
        .then(res => {
            const ms = Math.round(performance.now() - start);
            const elem = document.getElementById(labelId);
            if (res.ok) {
                elem.textContent = `OK, ${ms}ms`;
                elem.className = "text-green-400";
            } else {
                elem.textContent = `エラー`;
                elem.className = "text-red-400";
            }
        })
        .catch(() => {
            const elem = document.getElementById(labelId);
            elem.textContent = `失敗`;
            elem.className = "text-red-400";
        });
}

document.getElementById("openStatusModal").addEventListener("click", () => {
    document.getElementById("menuModal")?.classList.add("hidden");
    document.getElementById("statusModal").classList.remove("hidden");

    loadJsVersionsOnce();

    checkApi("/api/ping", "statusPing", "HEAD");
    checkApi("/api/weather", "statusWeather", "HEAD");
    checkApi("/api/schedule", "statusSchedule", "HEAD");
    checkApi("/api/status", "statusStatus", "HEAD");
    checkApi("/api/holidays", "statusHolidays", "HEAD");

    document.getElementById("statusUpdateTimePC").textContent =
        document.getElementById("last-update")?.textContent.replace("Last Update: ", "") ?? "--";

    const weatherLastUpdate = document.getElementById("weather-last-update")?.textContent;
    if (weatherLastUpdate && weatherLastUpdate.trim() !== "未取得") {
        document.getElementById("statusUpdateTimeWeather").textContent = weatherLastUpdate.trim();
    } else {
        document.getElementById("statusUpdateTimeWeather").textContent = "--";
    }
});


document.getElementById("closeStatusModal").addEventListener("click", () => {
    document.getElementById("statusModal").classList.add("hidden");
    document.getElementById("menuModal").classList.remove("hidden");
});

function setJsVersion(id, version) {
    const el = document.getElementById(`jsver-${id}-ver`);
    if (el) el.textContent = version;
}

async function fetchJsVersion(filename, id) {
    try {
        const res = await fetch(filename, {cache: "no-store"});
        const text = await res.text();
        const match = text.match(/This code Version:\s*([^\s]+)/);
        setJsVersion(id, match ? match[1] : "Unknown");
    } catch {
        setJsVersion(id, "Error");
    }
}

// バージョン取得は各JSファイルの再ダウンロードを伴うため、
// 起動時ではなくステータスモーダルを最初に開いたときに1回だけ実行する。
let jsVersionsLoaded = false;
function loadJsVersionsOnce() {
    if (jsVersionsLoaded) return;
    jsVersionsLoaded = true;

    const files = [
        "account.js", "calendar.js", "common.js", "devtools.js", "passkey.js",
        "script.js", "shift_modal.js", "shift_parser.js", "status.js",
        "subscription.js", "subscription_calendar.js", "tabdock_about.js",
        "toast.js", "ui_visibility.js", "weather.js"
    ];
    for (const file of files) {
        fetchJsVersion(file, file);
    }
}
