// 2025 TabDock: darui3018823 All rights reserved.
// All works created by darui3018823 associated with this repository are the intellectual property of darui3018823.
// Packages and other third-party materials used in this repository are subject to their respective licenses and copyrights.
// This code Version: 4.4.0_weather-r3

let weatherDetailData = [];
let weatherData = null;
let weatherDetailParsedData = {};

async function fetchWeather() {
    let tempAlertShown = false;

    function safeTempText(temp) {
        return temp?.celsius ?? "--";
    }

    const pref = localStorage.getItem("prefname");
    const city = localStorage.getItem("cityname");
    if (!pref || !city) return;

    document.getElementById("weather-title").textContent = `天気予報（地域：${pref}、${city}）`;

    try {
        const response = await fetch("/api/weather", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
                program_type: "Get_Weather",
                program_langs: "Golang",
                data: {
                    prefname: pref,
                    cityname: city
                }
            })
        });

        const data = await response.json();

        if (!data.body || !data.body.main_data) {
            console.error("weatherAPI: data.body.main_data is missing", data);
            return;
        }

        weatherData = JSON.parse(data.body.main_data);
        const forecasts = weatherData.forecasts;
        weatherDetailData = forecasts;

        const fetchedAt = data.body.fetched_at || data.body.fetchedAt;
        if (fetchedAt) {
            const time = new Date(fetchedAt);
            const formatted = time.toLocaleTimeString("ja-JP", {
                hour: "2-digit",
                minute: "2-digit",
                second: "2-digit"
            });

            const updateEl = document.getElementById("weather-last-update");
            if (updateEl) {
                updateEl.textContent = formatted;
            }

            const statusEl = document.getElementById("statusUpdateTimeWeather");
            if (statusEl) {
                statusEl.textContent = formatted;
            }
        }



        const todayTempEl = document.getElementById("weather-today-temp");
        const todayTelopEl = document.getElementById("weather-today-telop");
        const tomorrowTempEl = document.getElementById("weather-tomorrow-temp");
        const tomorrowTelopEl = document.getElementById("weather-tomorrow-telop");
        const tomorrowRainEl = document.getElementById("weather-tomorrow-rain");

        const nowHour = new Date().getHours();
        let rainKey = "";

        if (nowHour < 6) {
            rainKey = "T00_06";
        } else if (nowHour < 12) {
            rainKey = "T06_12";
        } else if (nowHour < 18) {
            rainKey = "T12_18";
        } else {
            rainKey = "T18_24";
        }

        const rainEl = document.getElementById("todayRain");
        rainEl.textContent = `降水確率: ${forecasts[0].chanceOfRain[rainKey] || "--%"}`;

        if (tomorrowRainEl && forecasts[1]?.chanceOfRain) {
            const rainObj = forecasts[1].chanceOfRain;
            const rainTimes = ["T00_06", "T06_12", "T12_18", "T18_24"];
            let vals = [];
            for (const key of rainTimes) {
                let val = rainObj[key];
                if (typeof val === "string" && val.trim().endsWith("%")) {
                    let num = parseInt(val.trim().replace("%", ""), 10);
                    if (!isNaN(num)) vals.push(num);
                }
            }
            if (vals.length > 0) {
                let avg = vals.reduce((a, b) => a + b, 0) / vals.length;
                let approx = Math.round(avg / 5) * 5;
                tomorrowRainEl.textContent = `降水確率: ${approx}%`;
            } else {
                tomorrowRainEl.textContent = "降水確率: --";
            }
        }

        const parsed = JSON.parse(data.body.main_data);
        weatherDetailData = parsed.forecasts;
        weatherOverview = parsed.description.bodyText || "";

        if (todayTempEl && todayTelopEl && forecasts[0]?.temperature) {
            const max = forecasts[0].temperature.max;
            const min = forecasts[0].temperature.min;
            const maxC = (max && max.celsius != null && max.celsius !== "") ? max.celsius : null;
            const minC = (min && min.celsius != null && min.celsius !== "") ? min.celsius : null;

            if (maxC !== null && minC !== null) {
                todayTempEl.textContent = `${maxC}℃ / ${minC}℃`;
            }
            if (typeof forecasts[0].telop === "string" && forecasts[0].telop.trim() !== "") {
                todayTelopEl.textContent = forecasts[0].telop;
            }

            if ((max?.celsius === null || min?.celsius === null) && !tempAlertShown) {
                Swal.fire({
                    icon: 'warning',
                    title: '本日の気温は未定です',
                    text: '気象庁の発表時刻により、気温がまだ未定の場合があります。',
                    timer: 6000,
                    showConfirmButton: false,
                    toast: true,
                    position: 'top-end'
                });
                tempAlertShown = true;
            }
        }

        if (tomorrowTempEl && tomorrowTelopEl && forecasts[1]?.temperature) {
            const max = forecasts[1].temperature.max;
            const min = forecasts[1].temperature.min;
            const maxC = (max && max.celsius != null && max.celsius !== "") ? max.celsius : null;
            const minC = (min && min.celsius != null && min.celsius !== "") ? min.celsius : null;

            if (maxC !== null && minC !== null) {
                tomorrowTempEl.textContent = `${maxC}℃ / ${minC}℃`;
            }
            if (typeof forecasts[1].telop === "string" && forecasts[1].telop.trim() !== "") {
                tomorrowTelopEl.textContent = forecasts[1].telop;
            }
        }

        Toast.fire({
            icon: 'info',
            title: '天気情報を更新しました'
        });

        setWeatherDetailEvents();

    } catch (err) {
        console.error("天気取得エラー:", err);
    }
}


function setWeatherDetailEvents() {
    const todayBtn = document.getElementById("todayDetailBtn");
    const tomorrowBtn = document.getElementById("tomorrowDetailBtn");
    const dayafterBtn = document.getElementById("dayafterDetailBtn");

    if (todayBtn) {
        todayBtn.onclick = () => {
            showDetail("today", "今日", weatherData.forecasts[0].detail, weatherData.description.bodyText);
        };
    }

    if (tomorrowBtn) {
        tomorrowBtn.onclick = () => {
            showDetail("tomorrow", "明日", weatherData.forecasts[1].detail, weatherData.description.bodyText);
        };
    }

    if (dayafterBtn) {
        dayafterBtn.onclick = () => {
            showDetail("dayafter", "明後日", weatherData.forecasts[2].detail, weatherData.description.bodyText);
        };
    }
}

function showDetail(key, label, detail, overview) {
    const modal = document.getElementById("modal");
    const modalTitle = document.getElementById("modalTitle");
    const modalText = document.getElementById("modalText");

    if (!modal || !modalTitle || !modalText) {
        console.error("Modal elements not found");
        return;
    }

    const index = key === "today" ? 0 : key === "tomorrow" ? 1 : 2;
    const rain = weatherData.forecasts[index].chanceOfRain;

    const rainHtml = Object.entries(rain)
        .map(([time, percent]) => {
            const label = time.replace("T", "").replace("_", "–");
            const numeric = parseInt(String(percent || '').replace('%', ''), 10);
            const safeValue = Number.isFinite(numeric) ? Math.max(0, Math.min(100, numeric)) : 0;
            const intensityClass = safeValue >= 70 ? 'bg-red-500' : safeValue >= 40 ? 'bg-yellow-400' : 'bg-blue-400';
            const textClass = safeValue >= 70 ? 'text-red-200' : safeValue >= 40 ? 'text-yellow-200' : 'text-blue-200';

            return `
                <div class="flex items-center gap-3">
                    <div class="w-20 text-xs text-white/80">${escapeHtml(label)}時</div>
                    <div class="flex-1 bg-white/10 rounded-full h-2 overflow-hidden">
                        <div class="h-full ${intensityClass}" style="width:${safeValue}%"></div>
                    </div>
                    <div class="w-12 text-xs text-right ${textClass}">${escapeHtml(percent || '--%')}</div>
                </div>
            `;
        }).join("");

    modalTitle.textContent = `${label} の天気の詳細`;
    modalText.innerHTML = `
        <p><strong>天気:</strong> ${escapeHtml(detail.weather)}</p>
        <p><strong>風:</strong> ${escapeHtml(detail.wind)}</p>
        <p><strong>波:</strong> ${escapeHtml(detail.wave)}</p>
        <div class="mt-2">
            <div class="font-semibold text-sm mb-1">降水確率</div>
            <div class="space-y-1">${rainHtml}</div>
        </div>
        <hr class="my-2 border-gray-600" />
        <p><strong>概況:</strong><br>${escapeHtml(overview || "情報なし").replace(/\n/g, '<br>')}</p>
    `;

    modal.classList.remove("hidden");
}

document.getElementById("modalCloseBtn")?.addEventListener("click", () => {
    document.getElementById("modal")?.classList.add("hidden");
});

function closeLocationModal() {
    document.getElementById("locationModal")?.classList.add("hidden");
}

document.addEventListener("DOMContentLoaded", () => {
    fetchWeather();
    setInterval(fetchWeather, 60 * 60 * 1000);

    const locationBtn = document.getElementById("locationBtn");
    if (locationBtn) {
        locationBtn.addEventListener("click", () => {
            document.getElementById("locationModal").classList.remove("hidden");
        });
    }

    const locationSave = document.getElementById("saveLocation");
    if (locationSave) {
        locationSave.addEventListener("click", () => {
            const pref = document.getElementById("prefInput").value.trim();
            const city = document.getElementById("cityInput").value.trim();
            if (pref && city) {
                localStorage.setItem("prefname", pref);
                localStorage.setItem("cityname", city);
                
                locationModal.classList.add("hidden");
                fetchWeather();
            } else {
                alert("都道府県名と市区町村名を両方入力してください。");
            }
        });
    }

    const closeBtns = document.querySelectorAll(".closeModalBtn");
    closeBtns.forEach(btn => {
        btn.addEventListener("click", closeModal);
    });

    const locationModal = document.getElementById("locationModal");
    const openLocationModalBtn = document.getElementById("openLocationModalBtn"); // 地域選択を開くボタン（仮）
    document.getElementById("closeLocationModal")?.addEventListener("click", closeLocationModal);
    document.getElementById("modalCloseBtn")?.addEventListener("click", closeWeatherDetailModal);
    const saveLocationBtn = document.getElementById("saveLocationBtn");

    if (openLocationModalBtn) {
        openLocationModalBtn.addEventListener("click", () => {
            locationModal.classList.remove("hidden");
        });
    }

    document.getElementById("closeLocationModal")?.addEventListener("click", () => {
        document.getElementById("locationModal")?.classList.add("hidden");
    });
    

    if (saveLocationBtn) {
        saveLocationBtn.addEventListener("click", () => {
            const pref = document.getElementById("prefInput").value.trim();
            const city = document.getElementById("cityInput").value.trim();

            if (pref && city) {
                localStorage.setItem("prefname", pref);
                localStorage.setItem("cityname", city);

                locationModal.classList.add("hidden");
                fetchWeather();
            } else {
                alert("都道府県名と市区町村名を両方入力してください。");
            }
        });
    }

    document.getElementById("todayDetailBtn").onclick = () => {
        showDetail("today", "今日", weatherData.forecasts[0].detail, weatherData.description.bodyText);
    };
    
    document.getElementById("tomorrowDetailBtn").onclick = () => {
        showDetail("tomorrow", "明日", weatherData.forecasts[1].detail, weatherData.description.bodyText);
    };
    
    document.getElementById("dayafterDetailBtn").onclick = () => {
        showDetail("dayafter", "明後日", weatherData.forecasts[2].detail, weatherData.description.bodyText);
    };    
});

function closeWeatherDetailModal() {
    document.getElementById("weatherDetailModal")?.classList.add("hidden");
}
